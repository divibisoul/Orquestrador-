package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/backend"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

type continuityPreflightContextKey struct{}

func skipContinuityPreflight(ctx context.Context) context.Context {
	return context.WithValue(ctx, continuityPreflightContextKey{}, true)
}

func continuityPreflightSkipped(ctx context.Context) bool {
	skipped, _ := ctx.Value(continuityPreflightContextKey{}).(bool)
	return skipped
}

// registerContinuityLifecycle discovers the current field and recovers scoped
// open work before routing; an optional append-only checkpoint is persisted
// after execution. Until N07 has a verified per-user principal, continuity scope
// is deployment-owned only. Client metadata must never select a tenant scope.
func registerContinuityLifecycle(engine *orchestrator.Engine, saraProxy *backend.SARAProxy) error {
	if engine == nil {
		return errors.New("orchestrator engine is required")
	}
	if err := engine.SetSubmitPreflight(func(ctx context.Context, message *protocol.Message) error {
		if message == nil {
			return errors.New("continuity preflight message is required")
		}
		if message.Metadata == nil {
			message.Metadata = make(map[string]string)
		}
		internalSkip := continuityPreflightSkipped(ctx)
		// Remove all caller-asserted preflight outputs before deriving fresh
		// evidence. Only this hook may repopulate these fields as verified.
		for _, key := range []string{
			"continuity_preflight_skip",
			"continuity_scope_user",
			"continuity_scope_agent",
			"continuity_preflight_state",
			"continuity_recovery_json",
			"continuity_recovery_count",
			"continuity_recovery_complete",
			"continuity_recovery_provenance",
			"soul_field_snapshot_json",
			"soul_field_discovery_state",
			"soul_field_snapshot_provenance",
		} {
			delete(message.Metadata, key)
		}
		if strings.HasPrefix(message.Operation, "sara.continuity.") || internalSkip {
			message.Metadata["continuity_preflight_state"] = "SKIPPED_INTERNAL_CONTINUITY_OPERATION"
			return nil
		}

		// A shared N07 application bearer authenticates the application, not
		// an individual end user. Until a verified principal adapter exists,
		// only deployment configuration may select the continuity partition.
		delete(message.Metadata, "continuity_scope_user")
		delete(message.Metadata, "continuity_scope_agent")
		scopeUser := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
		scopeAgent := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
		if scopeAgent == "" {
			scopeAgent = "SOUL.N07"
		}
		continuityRequired := strings.EqualFold(message.Metadata["continuity_preflight_required"], "true") ||
			strings.EqualFold(os.Getenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED"), "true")
		fieldRequired := strings.EqualFold(message.Metadata["field_discovery_required"], "true") ||
			strings.EqualFold(os.Getenv("SOUL_FIELD_DISCOVERY_REQUIRED"), "true")

		if scopeUser == "" {
			if continuityRequired {
				return errors.New("CONTINUITY_SCOPE_REQUIRED: set SOUL_CONTINUITY_SCOPE_USER in trusted deployment configuration")
			}
			message.Metadata["continuity_preflight_state"] = "UNSCOPED"
		} else {
			message.Metadata["continuity_scope_user"] = scopeUser
			message.Metadata["continuity_scope_agent"] = scopeAgent
			preflightCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
			recovered, err := saraProxy.ContinuityRecoverAll(
				preflightCtx, scopeUser, scopeAgent, false, "", message.CorrelationID,
			)
			cancel()
			if err != nil {
				return fmt.Errorf("CONTINUITY_PREFLIGHT_FAILED: %w", err)
			}
			durability, _ := recovered["durability_state"].(string)
			if continuityRequired && durability == "PROCESS_LOCAL_NOT_DURABLE" {
				return errors.New("CONTINUITY_DURABILITY_REQUIRED: SARA continuity memory is process-local")
			}
			raw, err := json.Marshal(recovered)
			if err != nil {
				return fmt.Errorf("encode continuity recovery: %w", err)
			}
			message.Metadata["continuity_recovery_json"] = string(raw)
			message.Metadata["continuity_recovery_provenance"] = "N07_PREFLIGHT_RECOVERY"
			message.Metadata["continuity_preflight_state"] = "RECOVERED"
			if durability == "PROCESS_LOCAL_NOT_DURABLE" {
				message.Metadata["continuity_preflight_state"] = "RECOVERED_NON_DURABLE"
			}
			message.Metadata["continuity_recovery_count"] = fmt.Sprintf("%v", recovered["recovered_count"])
			message.Metadata["continuity_recovery_complete"] = fmt.Sprintf("%v", recovered["recovery_complete"])
		}

		// A direct field-discovery request is already doing this work. For all
		// other operations, discover the field once and attach its snapshot.
		if message.Operation == orchestrator.FieldDiscoveryOperation || message.Operation == orchestrator.ExternalFederationDescribeOperation {
			return nil
		}
		registered := false
		for _, operation := range engine.Operations() {
			if operation == orchestrator.FieldDiscoveryOperation {
				registered = true
				break
			}
		}
		if !registered {
			message.Metadata["soul_field_discovery_state"] = "NOT_REGISTERED"
			if fieldRequired {
				return errors.New("SOUL_FIELD_DISCOVERY_REQUIRED: field discovery operation is not registered")
			}
			return nil
		}

		fieldCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		fieldCtx = skipContinuityPreflight(fieldCtx)
		fieldMessage := protocol.NewMessage(
			protocol.N07, protocol.N07, "command", orchestrator.FieldDiscoveryOperation, nil,
		)
		fieldMessage.CorrelationID = message.CorrelationID
		fieldResult, err := engine.Submit(fieldCtx, fieldMessage)
		cancel()
		if err != nil {
			message.Metadata["soul_field_discovery_state"] = "FAILED"
			message.Metadata["soul_field_discovery_error"] = err.Error()
			if fieldRequired {
				return fmt.Errorf("SOUL_FIELD_DISCOVERY_REQUIRED: %w", err)
			}
			return nil
		}
		fieldState := strings.TrimSpace(fieldResult.Metadata["field_overall_state"])
		if fieldState == "" {
			fieldState = "INDETERMINATE"
		}
		fieldReport := strings.TrimSpace(fieldResult.Metadata["field_report_json"])
		message.Metadata["soul_field_discovery_state"] = fieldState
		if fieldReport != "" {
			message.Metadata["soul_field_snapshot_json"] = fieldReport
			message.Metadata["soul_field_snapshot_provenance"] = "N07_PREFLIGHT_DISCOVERY"
		}
		if fieldRequired && (fieldState != "COMPLETE" || fieldReport == "") {
			return fmt.Errorf("SOUL_FIELD_DISCOVERY_REQUIRED: field snapshot state=%s", fieldState)
		}
		return nil
	}); err != nil {
		return err
	}

	return engine.SetSubmitPostflight(func(ctx context.Context, message protocol.Message, result *protocol.Result, handlerErr error) error {
		rawRecord := strings.TrimSpace(message.Metadata["continuity_record_json"])
		if rawRecord == "" || strings.HasPrefix(message.Operation, "sara.continuity.") {
			return nil
		}
		var record map[string]any
		if err := json.Unmarshal([]byte(rawRecord), &record); err != nil {
			return fmt.Errorf("CONTINUITY_RECORD_JSON_INVALID: %w", err)
		}
		// Postflight derives scope, participants, operation, trace and
		// correlation from trusted execution context. Caller-supplied values
		// are preserved in history with explicit unverified provenance.
		scopeUser := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
		if scopeUser == "" {
			return errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: SOUL_CONTINUITY_SCOPE_USER is required for checkpoint writes")
		}
		scopeAgent := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
		if scopeAgent == "" {
			scopeAgent = "SOUL.N07"
		}
		var fieldSnapshot map[string]any
		if rawField := strings.TrimSpace(message.Metadata["soul_field_snapshot_json"]); rawField != "" &&
			message.Metadata["soul_field_snapshot_provenance"] == "N07_PREFLIGHT_DISCOVERY" {
			if err := json.Unmarshal([]byte(rawField), &fieldSnapshot); err != nil {
				return fmt.Errorf("CONTINUITY_FIELD_SNAPSHOT_INVALID: %w", err)
			}
		}
		var recovery map[string]any
		if rawRecovery := strings.TrimSpace(message.Metadata["continuity_recovery_json"]); rawRecovery != "" &&
			message.Metadata["continuity_recovery_provenance"] == "N07_PREFLIGHT_RECOVERY" {
			if err := json.Unmarshal([]byte(rawRecovery), &recovery); err != nil {
				return fmt.Errorf("CONTINUITY_RECOVERY_SNAPSHOT_INVALID: %w", err)
			}
		}
		if err := backend.EnrichContinuityRecord(
			record, scopeUser, scopeAgent, message.Operation, message.TraceID,
			message.CorrelationID, message.Metadata["continuity_relation_id"],
			fieldSnapshot, recovery,
		); err != nil {
			return fmt.Errorf("CONTINUITY_RECORD_ENRICHMENT_FAILED: %w", err)
		}
		requireDurable := true
		if rawDurable := strings.TrimSpace(message.Metadata["continuity_record_require_durable"]); rawDurable != "" {
			parsed := strings.EqualFold(rawDurable, "true")
			if !parsed && !strings.EqualFold(rawDurable, "false") {
				return errors.New("CONTINUITY_RECORD_REQUIRE_DURABLE_MUST_BE_BOOLEAN")
			}
			requireDurable = parsed
		}
		recordCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		stored, err := saraProxy.ContinuityRecord(recordCtx, record, requireDurable, message.CorrelationID)
		if err != nil {
			return fmt.Errorf("CONTINUITY_CHECKPOINT_FAILED: %w", err)
		}
		if result.Metadata == nil {
			result.Metadata = make(map[string]string)
		}
		durability, _ := stored["durability_state"].(string)
		result.Metadata["continuity_record_state"] = "RECORDED"
		if durability == "PROCESS_LOCAL_NOT_DURABLE" {
			result.Metadata["continuity_record_state"] = "RECORDED_NON_DURABLE"
		}
		rawStored, err := json.Marshal(stored)
		if err != nil {
			return fmt.Errorf("encode continuity checkpoint result: %w", err)
		}
		result.Metadata["continuity_record_result_json"] = string(rawStored)
		if handlerErr != nil {
			result.Metadata["continuity_checkpoint_after_handler_error"] = "true"
		}
		return nil
	})
}
