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

// registerContinuityPreflight installs a bounded recovery step before N07
// routes scoped work. Scope values must come from a trusted caller or a
// deployment-owned environment configuration, not from inferred identity.
func registerContinuityPreflight(engine *orchestrator.Engine, saraProxy *backend.SARAProxy) error {
	if engine == nil {
		return errors.New("orchestrator engine is required")
	}
	return engine.SetSubmitPreflight(func(ctx context.Context, message *protocol.Message) error {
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
	})
}
