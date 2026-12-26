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
		delete(message.Metadata, "continuity_preflight_skip")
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
		// Postflight also enforces the deployment-owned scope. A caller may
		// provide a record body, but may not write into another user's partition.
		scopeUser := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
		if scopeUser == "" {
			return errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: SOUL_CONTINUITY_SCOPE_USER is required for checkpoint writes")
		}
		scopeAgent := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
		if scopeAgent == "" {
			scopeAgent = "SOUL.N07"
		}
		record["scope_user"] = scopeUser
		record["scope_agent"] = scopeAgent
		if strings.TrimSpace(fmt.Sprint(record["relation_id"])) == "" || record["relation_id"] == nil {
			if relationID := strings.TrimSpace(message.Metadata["continuity_relation_id"]); relationID != "" {
				record["relation_id"] = relationID
			}
		}
		relationContext, ok := record["relation_context"].(map[string]any)
		if !ok {
			if record["relation_context"] != nil {
				return errors.New("CONTINUITY_RELATION_CONTEXT_MUST_BE_OBJECT")
			}
			relationContext = make(map[string]any)
		}
		if _, exists := relationContext["participants"]; !exists {
			participants := make([]map[string]string, 0, 2)
			if scopeUser := strings.TrimSpace(fmt.Sprint(record["scope_user"])); scopeUser != "" && scopeUser != "<nil>" {
				participants = append(participants, map[string]string{"id": scopeUser, "role": "user"})
			}
			if scopeAgent := strings.TrimSpace(fmt.Sprint(record["scope_agent"])); scopeAgent != "" && scopeAgent != "<nil>" {
				participants = append(participants, map[string]string{"id": scopeAgent, "role": "assistant"})
			}
			relationContext["participants"] = participants
		}
		if _, exists := relationContext["n07_operation"]; !exists {
			relationContext["n07_operation"] = message.Operation
		}
		if _, exists := relationContext["correlation_id"]; !exists {
			relationContext["correlation_id"] = message.CorrelationID
		}
		if rawField := strings.TrimSpace(message.Metadata["soul_field_snapshot_json"]); rawField != "" {
			var fieldSnapshot map[string]any
			if err := json.Unmarshal([]byte(rawField), &fieldSnapshot); err != nil {
				return fmt.Errorf("CONTINUITY_FIELD_SNAPSHOT_INVALID: %w", err)
			}
			if _, exists := relationContext["soul_field_snapshot"]; !exists {
				relationContext["soul_field_snapshot"] = fieldSnapshot
			}
		}
		if rawRecovery := strings.TrimSpace(message.Metadata["continuity_recovery_json"]); rawRecovery != "" {
			var recovery map[string]any
			if err := json.Unmarshal([]byte(rawRecovery), &recovery); err != nil {
				return fmt.Errorf("CONTINUITY_RECOVERY_SNAPSHOT_INVALID: %w", err)
			}
			if _, exists := relationContext["continuity_recovery"]; !exists {
				relationContext["continuity_recovery"] = recovery
			}
		}
		record["relation_context"] = relationContext
		if strings.TrimSpace(fmt.Sprint(record["source"])) == "" || record["source"] == nil {
			record["source"] = "N07:" + message.Operation
		}
		if strings.TrimSpace(fmt.Sprint(record["source_ref"])) == "" || record["source_ref"] == nil {
			record["source_ref"] = message.TraceID
		}
		if strings.TrimSpace(fmt.Sprint(record["correlation_id"])) == "" || record["correlation_id"] == nil {
			record["correlation_id"] = message.CorrelationID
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
