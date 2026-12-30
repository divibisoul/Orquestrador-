package main

import (
	"context"
	"encoding/hex"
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

func validateContinuityDurabilityProof(recovered map[string]any, scopeUser, scopeAgent string) error {
	proof, ok := recovered["durability_proof"].(map[string]any)
	if !ok {
		return errors.New("CONTINUITY_DURABILITY_PROOF_MISSING")
	}
	if proof["scope_user"] != scopeUser || proof["scope_agent"] != scopeAgent {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SCOPE_MISMATCH")
	}
	for _, key := range []string{
		"write_readback_verified",
		"restart_recovery_verified",
		"restore_verified",
		"integrity_verified",
	} {
		if verified, ok := proof[key].(bool); !ok || !verified {
			return fmt.Errorf("CONTINUITY_DURABILITY_PROOF_%s_MISSING", strings.ToUpper(key))
		}
	}
	proofHash, ok := proof["snapshot_sha256"].(string)
	if !ok || len(proofHash) != 64 {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SNAPSHOT_HASH_INVALID")
	}
	if _, err := hex.DecodeString(proofHash); err != nil {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SNAPSHOT_HASH_INVALID")
	}
	recoveredHash, ok := recovered["snapshot_sha256"].(string)
	if !ok || !strings.EqualFold(proofHash, recoveredHash) {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SNAPSHOT_HASH_MISMATCH")
	}
	verifiedAt, ok := proof["verified_at"].(string)
	if !ok {
		return errors.New("CONTINUITY_DURABILITY_PROOF_TIMESTAMP_INVALID")
	}
	if _, err := time.Parse(time.RFC3339Nano, verifiedAt); err != nil {
		return errors.New("CONTINUITY_DURABILITY_PROOF_TIMESTAMP_INVALID")
	}
	sourceCommit, ok := proof["source_commit"].(string)
	if !ok || (len(sourceCommit) != 40 && len(sourceCommit) != 64) {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SOURCE_COMMIT_INVALID")
	}
	if _, err := hex.DecodeString(sourceCommit); err != nil {
		return errors.New("CONTINUITY_DURABILITY_PROOF_SOURCE_COMMIT_INVALID")
	}
	for _, key := range []string{"test_run_ref", "verification_ref"} {
		value, ok := proof[key].(string)
		if !ok || strings.TrimSpace(value) == "" {
			return fmt.Errorf("CONTINUITY_DURABILITY_PROOF_%s_MISSING", strings.ToUpper(key))
		}
	}
	return nil
}

// registerContinuityLifecycle discovers the current field and recovers scoped
// open work before routing; an optional append-only checkpoint is persisted
// after execution. Until N07 has a verified per-user principal, continuity scope
// is deployment-owned only. Client metadata must never select a tenant scope.
func registerContinuityLifecycle(engine *orchestrator.Engine, saraProxy *backend.SARAProxy) error {
	if engine == nil {
		return errors.New("orchestrator engine is required")
	}
	if saraProxy == nil {
		return errors.New("SARA proxy is required for continuity lifecycle")
	}
	if err := engine.SetSubmitPreflight(func(ctx context.Context, message *protocol.Message) error {
		if message == nil {
			return errors.New("continuity preflight message is required")
		}
		if message.Metadata == nil {
			message.Metadata = make(map[string]string)
		}
		internalSkip := continuityPreflightSkipped(ctx)
		protected := saraProxy.ProtectedContinuityMode()
		untrusted := protected && !backend.ContinuityAppAuthorized(ctx)
		// Keep the stronger live gateway boundary: a shared peer may not ask
		// for private continuity or inject checkpoint metadata at all.
		if untrusted && !internalSkip {
			if strings.HasPrefix(message.Operation, "sara.continuity.") {
				return errors.New("CONTINUITY_APP_AUTH_REQUIRED")
			}
			for key, value := range message.Metadata {
				if strings.HasPrefix(key, "continuity_") && strings.TrimSpace(value) != "" {
					return errors.New("CONTINUITY_APP_AUTH_REQUIRED")
				}
			}
		}
		if protected && strings.EqualFold(message.Metadata["continuity_preflight_skip"], "true") {
			return errors.New("CONTINUITY_PREFLIGHT_SKIP_DENIED")
		}
		// Remove all caller-asserted preflight outputs before deriving fresh
		// evidence. Only this hook may repopulate these fields as verified.
		for _, key := range []string{
			"continuity_preflight_skip",
			"continuity_record_require_durable",
			"continuity_record_state",
			"continuity_record_durability_state",
			"continuity_record_result_json",
			"continuity_checkpoint_after_handler_error",
			"continuity_recovery_durability_state",
			"continuity_scope_user",
			"continuity_scope_agent",
			"continuity_preflight_state",
			"continuity_recovery_json",
			"continuity_recovery_count",
			"continuity_recovery_complete",
			"continuity_recovery_provenance",
			"soul_field_snapshot_json",
			"soul_field_discovery_state",
			"soul_field_discovery_error",
			"soul_field_snapshot_provenance",
		} {
			delete(message.Metadata, key)
		}
		internalContinuityOperation := strings.HasPrefix(message.Operation, "sara.continuity.") &&
			message.Source == protocol.N07 && message.Target == protocol.N07
		if (internalContinuityOperation && (!protected || backend.ContinuityAppAuthorized(ctx))) || internalSkip {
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

		if untrusted {
			// Public peer operations continue without private task recovery.
			// A configured mandatory policy is not weakened by the caller.
			if continuityRequired {
				return errors.New("CONTINUITY_APP_AUTH_REQUIRED")
			}
			scopeUser, scopeAgent = "", ""
		}
		if protected && !untrusted {
			if raw := strings.TrimSpace(message.Metadata["continuity_record_json"]); raw != "" {
				var record map[string]any
				if err := json.Unmarshal([]byte(raw), &record); err != nil || record == nil {
					return errors.New("CONTINUITY_RECORD_JSON_INVALID")
				}
				if scopeUser == "" {
					return errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED")
				}
				if err := backend.CheckContinuityRecordScope(record, scopeUser, scopeAgent); err != nil {
					return err
				}
			}
		}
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
			integrityVerified, ok := recovered["integrity_verified"].(bool)
			if !ok || !integrityVerified {
				return errors.New("CONTINUITY_RECOVERY_INTEGRITY_UNVERIFIED")
			}
			recoveryComplete, ok := recovered["recovery_complete"].(bool)
			if !ok || !recoveryComplete {
				return errors.New("CONTINUITY_RECOVERY_INCOMPLETE")
			}
			durability, ok := recovered["durability_state"].(string)
			durability = strings.TrimSpace(durability)
			if !ok || durability == "" {
				if continuityRequired {
					return errors.New("CONTINUITY_DURABILITY_UNKNOWN: SARA did not return an explicit durability state")
				}
				durability = "DURABILITY_UNKNOWN"
			}
			if durability == "DURABLE_VERIFIED" {
				if proofErr := validateContinuityDurabilityProof(recovered, scopeUser, scopeAgent); proofErr != nil {
					if continuityRequired {
						return proofErr
					}
					durability = "DURABILITY_PROOF_INVALID"
				}
			}
			if continuityRequired && durability != "DURABLE_VERIFIED" {
				return fmt.Errorf("CONTINUITY_DURABILITY_NOT_VERIFIED: state=%s; restart recovery and restore verification are required", durability)
			}
			// Never propagate an unvalidated positive durability label as
			// evidence in the recovery document itself.
			if durability != "DURABLE_VERIFIED" {
				recovered["durability_state"] = durability
				recovered["durability_proof_verification_state"] = "NOT_VERIFIED"
			} else {
				recovered["durability_proof_verification_state"] = "PROVIDER_RECEIPT_STRUCTURE_VERIFIED"
			}
			raw, err := json.Marshal(recovered)
			if err != nil {
				return fmt.Errorf("encode continuity recovery: %w", err)
			}
			message.Metadata["continuity_recovery_json"] = string(raw)
			message.Metadata["continuity_recovery_provenance"] = "N07_PREFLIGHT_RECOVERY"
			message.Metadata["continuity_recovery_durability_state"] = durability
			message.Metadata["continuity_preflight_state"] = "RECOVERED"
			switch durability {
			case "DURABLE_VERIFIED":
				message.Metadata["continuity_preflight_state"] = "RECOVERED_DURABLE_VERIFIED"
			case "PROCESS_LOCAL_NOT_DURABLE":
				message.Metadata["continuity_preflight_state"] = "RECOVERED_NON_DURABLE"
			case "FILE_BACKED_NOT_RESTART_VERIFIED", "FILE_BACKED_LOADED_NOT_RESTART_VERIFIED":
				message.Metadata["continuity_preflight_state"] = "RECOVERED_NOT_RESTART_VERIFIED"
			default:
				message.Metadata["continuity_preflight_state"] = "RECOVERED_DURABILITY_UNKNOWN"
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
		if saraProxy.ProtectedContinuityMode() && !backend.ContinuityAppAuthorized(ctx) {
			return nil
		}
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
		if saraProxy.ProtectedContinuityMode() {
			if err := backend.CheckContinuityRecordScope(record, scopeUser, scopeAgent); err != nil {
				return err
			}
		}
		if err := backend.EnrichContinuityRecord(
			record, scopeUser, scopeAgent, message.Operation, message.TraceID,
			message.CorrelationID, message.Metadata["continuity_relation_id"],
			fieldSnapshot, recovery,
		); err != nil {
			return fmt.Errorf("CONTINUITY_RECORD_ENRICHMENT_FAILED: %w", err)
		}
		// Durability policy is deployment-owned. Caller metadata cannot weaken it.
		requireDurable := true
		if rawDurable := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_RECORD_REQUIRE_DURABLE")); rawDurable != "" {
			if strings.EqualFold(rawDurable, "true") {
				requireDurable = true
			} else if strings.EqualFold(rawDurable, "false") {
				requireDurable = false
			} else {
				return errors.New("SOUL_CONTINUITY_RECORD_REQUIRE_DURABLE_MUST_BE_BOOLEAN")
			}
		}
		if saraProxy.ProtectedContinuityMode() && !requireDurable {
			return errors.New("CONTINUITY_DURABILITY_REQUIRED")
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
		durability = strings.TrimSpace(durability)
		result.Metadata["continuity_record_durability_state"] = durability
		switch durability {
		case "DURABLE_VERIFIED":
			if proofErr := validateContinuityDurabilityProof(stored, scopeUser, scopeAgent); proofErr != nil {
				return proofErr
			}
			result.Metadata["continuity_record_state"] = "RECORDED_DURABLE_VERIFIED"
		case "FILE_PERSISTED_NOT_RESTART_VERIFIED":
			result.Metadata["continuity_record_state"] = "RECORDED_NOT_RESTART_VERIFIED"
		case "PROCESS_LOCAL_NOT_DURABLE":
			if requireDurable {
				return errors.New("CONTINUITY_CHECKPOINT_NOT_DURABLE")
			}
			result.Metadata["continuity_record_state"] = "RECORDED_NON_DURABLE"
		default:
			if requireDurable {
				return fmt.Errorf("CONTINUITY_CHECKPOINT_DURABILITY_UNKNOWN: state=%s", durability)
			}
			result.Metadata["continuity_record_state"] = "RECORDED_DURABILITY_UNKNOWN"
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
