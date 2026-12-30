package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

const SmolMetricsOperation = "mesh.agent.metrics.audit@1.0.0"

func RegisterSmolMetrics(e *Engine, a *supergpu.SmolMetrics) error {
	if e == nil {
		return errors.New("SMOL_METRICS_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(SmolMetricsOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		r := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.monitoring.smolagents", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "semantic_owner": "N06", "persistence_owner": "SARA", "scope": "READ_ONLY_CALLER_STEP_METRICS"}}
		fail := func(err error) (protocol.Result, error) { r.Error = err.Error(); return r, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("SMOL_METRICS_PEER_INVALID"))
		}
		proof, err := a.Audit(ctx, json.RawMessage(m.Metadata["smol_metrics_json"]))
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		r.Status = "ok"
		r.Metadata["smol_metrics_json"] = string(out)
		return r, nil
	})
}
