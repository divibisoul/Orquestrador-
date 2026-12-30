package backend

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/divibisoul/Orquestrador-/protocol"
)

// Newly recovered governance capabilities never create a new direct SARA
// connection. Existing legacy operations retain their explicit migration path.
func (p *SARAProxy) ccroRequest(ctx context.Context, capability string, payload map[string]any, correlationID string) (map[string]any, error) {
	if p == nil || p.MeshRouting == nil || !p.MeshRouting.selected(capability) {
		return nil, errors.New("SARA_CCRO_MESH_NOT_SELECTED")
	}
	var out map[string]any
	err := p.meshRequest(ctx, capability, payload, correlationID, &out)
	return out, err
}
func (p *SARAProxy) CCRODescribe(ctx context.Context, correlationID string) (map[string]any, error) {
	return p.ccroRequest(ctx, "sara.ccro.describe@1.0.0", map[string]any{}, correlationID)
}
func (p *SARAProxy) CCROValidate(ctx context.Context, correlationID string) (map[string]any, error) {
	return p.ccroRequest(ctx, "sara.ccro.validate@1.0.0", map[string]any{}, correlationID)
}
func (p *SARAProxy) CCROTransition(ctx context.Context, currentState, nextState string, evidence map[string]any, correlationID string) (map[string]any, error) {
	currentState = strings.TrimSpace(currentState)
	nextState = strings.TrimSpace(nextState)
	if currentState == "" || nextState == "" || len(evidence) == 0 {
		return nil, errors.New("current state, next state and evidence are required")
	}
	return p.ccroRequest(ctx, "sara.ccro.transition@1.0.0", map[string]any{"current_state": currentState, "next_state": nextState, "evidence": evidence}, correlationID)
}
func (p *SARAProxy) CCROReopen(ctx context.Context, currentState, targetState, reason string, provenanceRefs []string, correlationID string) (map[string]any, error) {
	currentState = strings.TrimSpace(currentState)
	targetState = strings.TrimSpace(targetState)
	reason = strings.TrimSpace(reason)
	if currentState == "" || targetState == "" || reason == "" || len(provenanceRefs) == 0 {
		return nil, errors.New("current state, target state, reason and provenance references are required")
	}
	for _, ref := range provenanceRefs {
		if strings.TrimSpace(ref) == "" {
			return nil, errors.New("provenance reference is empty")
		}
	}
	return p.ccroRequest(ctx, "sara.ccro.reopen@1.0.0", map[string]any{"current_state": currentState, "target_state": targetState, "reason": reason, "provenance_refs": provenanceRefs}, correlationID)
}
func (p *SARAProxy) ccroMeshOperation(ctx context.Context, m protocol.Message) (protocol.Result, error) {
	var raw = strings.TrimSpace(m.Metadata["sara_ccro_json"])
	payload := map[string]any{}
	fail := func(err error) (protocol.Result, error) {
		result, _ := p.saraResult(m, nil, err)
		result.Metadata["sara_transport"] = "NOT_DISPATCHED"
		result.Metadata["sara_transport_state"] = "NOT_DISPATCHED_CCRO_VALIDATION"
		return result, err
	}
	if raw == "" && m.Source == protocol.N07 {
		switch m.Operation {
		case "sara.ccro.transition@1.0.0":
			evidenceRaw := strings.TrimSpace(m.Metadata["sara_ccro_evidence_json"])
			var evidence map[string]any
			if len(evidenceRaw) > 262144 || json.Unmarshal([]byte(evidenceRaw), &evidence) != nil || len(evidence) == 0 {
				return fail(errors.New("metadata.sara_ccro_evidence_json must be a non-empty JSON object"))
			}
			out, err := p.CCROTransition(ctx, m.Metadata["sara_ccro_current_state"], m.Metadata["sara_ccro_next_state"], evidence, m.CorrelationID)
			return p.saraResult(m, out, err)
		case "sara.ccro.reopen@1.0.0":
			refsRaw := strings.TrimSpace(m.Metadata["sara_ccro_provenance_refs_json"])
			var refs []string
			if len(refsRaw) > 262144 || json.Unmarshal([]byte(refsRaw), &refs) != nil || len(refs) == 0 {
				return fail(errors.New("metadata.sara_ccro_provenance_refs_json must be a non-empty JSON array"))
			}
			out, err := p.CCROReopen(ctx, m.Metadata["sara_ccro_current_state"], m.Metadata["sara_ccro_target_state"], m.Metadata["sara_ccro_reason"], refs, m.CorrelationID)
			return p.saraResult(m, out, err)
		}
	}
	if len(raw) > 262144 {
		return fail(errors.New("SARA_CCRO_PAYLOAD_BOUND"))
	}
	if raw != "" {
		if err := json.Unmarshal([]byte(raw), &payload); err != nil || payload == nil {
			return fail(errors.New("SARA_CCRO_PAYLOAD_INVALID"))
		}
	}
	switch m.Operation {
	case "sara.ccro.describe@1.0.0", "sara.ccro.validate@1.0.0":
		if len(payload) != 0 {
			return fail(errors.New("SARA_CCRO_UNEXPECTED_PAYLOAD"))
		}
	case "sara.ccro.transition@1.0.0", "sara.ccro.reopen@1.0.0":
		if len(payload) == 0 {
			return fail(errors.New("SARA_CCRO_PAYLOAD_REQUIRED"))
		}
	default:
		return fail(errors.New("SARA_CCRO_ROUTE_LACUNA"))
	}
	if p.MeshRouting == nil || !p.MeshRouting.selected(m.Operation) {
		return fail(errors.New("SARA_CCRO_MESH_NOT_SELECTED"))
	}
	var out map[string]any
	err := p.meshRequest(ctx, m.Operation, payload, m.CorrelationID, &out)
	return p.saraResult(m, out, err)
}
