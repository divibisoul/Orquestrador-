package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"io"
	"strings"
)

const RayCapacityOperation = "mesh.supergpu.capacity.audit@1.0.0"

func RegisterRayCapacity(e *Engine, r *supergpu.Runtime, a *supergpu.RayCapacity) error {
	if e == nil || r == nil {
		return errors.New("RAY_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(RayCapacityOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.supergpu.ray", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "READ_ONLY_CAPACITY_OBSERVATION"}}
		fail := func(err error) (protocol.Result, error) { result.Error = err.Error(); return result, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("RAY_SOURCE_INVALID"))
		}
		raw := m.Metadata["ray_capacity_json"]
		if len(raw) > 65536 {
			return fail(errors.New("RAY_INPUT_BOUND"))
		}
		var input struct {
			Demands []supergpu.RayDemand `json:"demands"`
		}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			return fail(errors.New("RAY_DEMAND_INVALID"))
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return fail(errors.New("RAY_DEMAND_INVALID"))
		}
		receipt, err := a.Audit(ctx, r, input.Demands)
		if err != nil {
			return fail(err)
		}
		encoded, err := json.Marshal(receipt)
		if err != nil {
			return fail(err)
		}
		result.Status = "ok"
		result.Metadata["ray_capacity_json"] = string(encoded)
		return result, nil
	})
}
