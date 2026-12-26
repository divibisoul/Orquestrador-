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

// registerContinuityLifecycle installs recovery before routing and an optional
// append-only checkpoint after execution. Scope values must come from a
// trusted caller or deployment-owned configuration, never inferred identity.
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
		if strings.HasPrefix(message.Operation, "sara.continuity.") || strings.EqualFold(message.Metadata["continuity_preflight_skip"], "true") {
			message.Metadata["continuity_preflight_state"] = "SKIPPED_INTERNAL_CONTINUITY_OPERATION"
			return nil
		}

		scopeUser := strings.TrimSpace(message.Metadata["continuity_scope_user"])
		if scopeUser == "" {
			scopeUser = strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
		}
		scopeAgent := strings.TrimSpace(message.Metadata["continuity_scope_agent"])
		if scopeAgent == "" {
			scopeAgent = strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
		}
		if scopeAgent == "" {
			scopeAgent = "SOUL.N07"
		}
		required := strings.EqualFold(message.Metadata["continuity_preflight_required"], "true") ||
			strings.EqualFold(os.Getenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED"), "true")

		if scopeUser == "" {
			if required {
				return errors.New("CONTINUITY_SCOPE_REQUIRED: set trusted continuity_scope_user or SOUL_CONTINUITY_SCOPE_USER")
			}
			message.Metadata["continuity_preflight_state"] = "UNSCOPED"
			return nil
		}
		message.Metadata["continuity_scope_user"] = scopeUser
		message.Metadata["continuity_scope_agent"] = scopeAgent

		preflightCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
		defer cancel()
		recovered, err := saraProxy.ContinuityRecover(
			preflightCtx, scopeUser, scopeAgent, false, "", 20, message.CorrelationID,
		)
		if err != nil {
			return fmt.Errorf("CONTINUITY_PREFLIGHT_FAILED: %w", err)
		}
		durability, _ := recovered["durability_state"].(string)
		if required && durability == "PROCESS_LOCAL_NOT_DURABLE" {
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
