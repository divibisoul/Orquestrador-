package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

const AgentScopeChunkOperation = "mesh.knowledge.chunk.audit@1.0.0"

func RegisterAgentScopeChunk(e *Engine, a *supergpu.AgentScopeChunk) error {
	if e == nil {
		return errors.New("AGENTSCOPE_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(AgentScopeChunkOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		r := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.knowledge.agentscope", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "semantic_owner": "N03", "persistence_owner": "SARA", "scope": "READ_ONLY_CALLER_SECTIONS"}}
		fail := func(err error) (protocol.Result, error) { r.Error = err.Error(); return r, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("AGENTSCOPE_PEER_INVALID"))
		}
		proof, err := a.Audit(ctx, json.RawMessage(m.Metadata["agentscope_chunk_json"]))
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		r.Status = "ok"
		r.Metadata["agentscope_chunk_json"] = string(out)
		return r, nil
	})
}
