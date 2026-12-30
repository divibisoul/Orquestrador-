package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

const SwarmReadinessOperation = "mesh.workflow.readiness.audit@1.0.0"

func RegisterSwarmReadiness(e *Engine, a *supergpu.SwarmReadiness) error {
	if e == nil {
		return errors.New("SWARM_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(SwarmReadinessOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		r := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.workflow.swarmclaw", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "READ_ONLY_CALLER_DAG_READINESS"}}
		fail := func(err error) (protocol.Result, error) { r.Error = err.Error(); return r, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("SWARM_PEER_INVALID"))
		}
		proof, err := a.Audit(ctx, json.RawMessage(m.Metadata["swarm_readiness_json"]))
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		r.Status = "ok"
		r.Metadata["swarm_readiness_json"] = string(out)
		return r, nil
	})
}
