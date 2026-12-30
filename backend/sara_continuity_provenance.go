package backend

import (
	"errors"
	"os"
	"strings"
)

func trustedContinuityScope() (string, string, error) {
	user := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
	if user == "" {
		return "", "", errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: SOUL_CONTINUITY_SCOPE_USER is required")
	}
	agent := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
	if agent == "" {
		agent = "SOUL.N07"
	}
	if len(user) > 256 || len(agent) > 128 {
		return "", "", errors.New("CONTINUITY_SCOPE_INVALID: deployment scope exceeds SARA limits")
	}
	return user, agent, nil
}

func preserveContinuityRequestValue(target map[string]any, key string, value any) {
	if value == nil {
		return
	}
	historyKey := key + "_history"
	// Previous histories may themselves be caller assertions. Preserve the
	// entire value with an explicit boundary rather than promoting its labels.
	history := []any{}
	if prior, exists := target[historyKey]; exists && prior != nil {
		history = append(history, map[string]any{"value": prior, "source": "REQUEST_PAYLOAD_HISTORY", "verification_state": "UNVERIFIED"})
	}
	history = append(history, map[string]any{
		"value":              value,
		"source":             "REQUEST_PAYLOAD",
		"verification_state": "UNVERIFIED",
	})
	target[historyKey] = history
}

func setTrustedContinuityValue(target map[string]any, key string, value any, provenance string) {
	if previous, exists := target[key]; exists {
		preserveContinuityRequestValue(target, key, previous)
	}
	target[key] = value
	target[key+"_provenance"] = provenance
}

func markContinuityRequestValueUnverified(target map[string]any, key string) {
	if _, exists := target[key]; exists {
		target[key+"_provenance"] = "REQUEST_PAYLOAD_UNVERIFIED"
	} else if _, exists := target[key+"_provenance"]; exists {
		target[key+"_provenance"] = "REQUEST_PAYLOAD_UNVERIFIED"
	}
}

// EnrichContinuityRecord preserves caller payloads as unverified history while
// applying deployment-owned scope and execution-derived provenance.
func EnrichContinuityRecord(
	record map[string]any,
	scopeUser, scopeAgent, operation, traceID, correlationID, relationID string,
	fieldSnapshot, recovery map[string]any,
) error {
	if record == nil {
		return errors.New("continuity record is required")
	}
	if strings.TrimSpace(scopeUser) == "" || strings.TrimSpace(scopeAgent) == "" {
		return errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: trusted deployment scope is required")
	}

	setTrustedContinuityValue(record, "scope_user", scopeUser, "TRUSTED_DEPLOYMENT_CONFIGURATION")
	setTrustedContinuityValue(record, "scope_agent", scopeAgent, "TRUSTED_DEPLOYMENT_CONFIGURATION")
	setTrustedContinuityValue(record, "source", "N07:"+operation, "N07_EXECUTION")
	setTrustedContinuityValue(record, "source_ref", traceID, "N07_TRACE")
	setTrustedContinuityValue(record, "correlation_id", correlationID, "N07_CORRELATION")

	if strings.TrimSpace(relationID) != "" {
		setTrustedContinuityValue(record, "relation_id", strings.TrimSpace(relationID), "REQUEST_RELATION_METADATA")
	} else {
		markContinuityRequestValueUnverified(record, "relation_id")
	}

	relationContext, ok := record["relation_context"].(map[string]any)
	if !ok {
		if existing, exists := record["relation_context"]; exists && existing != nil {
			return errors.New("continuity record relation_context must be an object")
		}
		relationContext = make(map[string]any)
	}
	participants := []any{
		map[string]any{"id": scopeUser, "role": "user", "provenance": "TRUSTED_DEPLOYMENT_CONFIGURATION"},
		map[string]any{"id": scopeAgent, "role": "agent", "provenance": "TRUSTED_DEPLOYMENT_CONFIGURATION"},
	}
	setTrustedContinuityValue(relationContext, "participants", participants, "N07_EXECUTION_CONTEXT")
	setTrustedContinuityValue(relationContext, "n07_operation", operation, "N07_EXECUTION")
	setTrustedContinuityValue(relationContext, "correlation_id", correlationID, "N07_CORRELATION")

	if fieldSnapshot != nil {
		setTrustedContinuityValue(relationContext, "soul_field_snapshot", fieldSnapshot, "N07_PREFLIGHT_DISCOVERY")
	} else {
		markContinuityRequestValueUnverified(relationContext, "soul_field_snapshot")
	}
	if recovery != nil {
		setTrustedContinuityValue(relationContext, "continuity_recovery", recovery, "N07_PREFLIGHT_RECOVERY")
	} else {
		markContinuityRequestValueUnverified(relationContext, "continuity_recovery")
	}
	// SARA's continuity schema preserves relation_context; arbitrary top-level
	// *_history fields may be normalized away. Persist the origin trail inside
	// that verified contract field, with the caller assertions labeled unverified.
	origin := map[string]any{
		"scope_user": scopeUser, "scope_agent": scopeAgent, "source": "N07:" + operation,
		"source_ref": traceID, "correlation_id": correlationID,
		"provenance": "N07_EXECUTION_CONTEXT",
	}
	prior := map[string]any{}
	for _, key := range []string{"scope_user", "scope_agent", "source", "source_ref", "correlation_id", "relation_id"} {
		if h, exists := record[key+"_history"]; exists {
			prior[key] = h
		}
	}
	if len(prior) > 0 {
		origin["caller_assertions"] = prior
		origin["caller_assertions_state"] = "UNVERIFIED"
	}
	setTrustedContinuityValue(relationContext, "n07_origin_provenance", origin, "N07_EXECUTION_CONTEXT")
	record["relation_context"] = relationContext
	return nil
}

// CheckContinuityRecordScope rejects conflicting identity rather than accepting
// the caller's partition selection. Missing values are filled by trusted config.
func CheckContinuityRecordScope(record map[string]any, user, agent string) error {
	if record == nil {
		return errors.New("CONTINUITY_RECORD_REQUIRED")
	}
	for k, expected := range map[string]string{"scope_user": user, "scope_agent": agent} {
		if value, exists := record[k]; exists && value != nil && value != "" && value != expected {
			return errors.New("CONTINUITY_SCOPE_DENIED")
		}
	}
	return nil
}
