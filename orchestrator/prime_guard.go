package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

const PrimeGuardOperation = "mesh.tool.arguments.audit@1.0.0"

func RegisterPrimeGuard(e *Engine, a *supergpu.PrimeGuard) error {
	if e == nil {
		return errors.New("PRIME_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(PrimeGuardOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		r := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.tools.prime", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "READ_ONLY_FIXED_CPU_ARGUMENT_VALIDATION"}}
		fail := func(err error) (protocol.Result, error) { r.Error = err.Error(); return r, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("PRIME_PEER_INVALID"))
		}
		proof, err := a.Audit(ctx, json.RawMessage(m.Metadata["prime_guard_json"]))
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		r.Status = "ok"
		r.Metadata["prime_guard_json"] = string(out)
		return r, nil
	})
}
