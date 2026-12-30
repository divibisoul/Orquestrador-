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

const MegatronBatchOperation = "mesh.supergpu.batch.plan@1.0.0"

func RegisterMegatronBatch(e *Engine, a *supergpu.MegatronBatch) error {
	if e == nil {
		return errors.New("MEGATRON_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(MegatronBatchOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.supergpu.megatron", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "READ_ONLY_BATCH_PLAN"}}
		fail := func(err error) (protocol.Result, error) { result.Error = err.Error(); return result, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("MEGATRON_SOURCE_INVALID"))
		}
		raw := m.Metadata["megatron_batch_json"]
		if len(raw) > 262144 {
			return fail(errors.New("MEGATRON_INPUT_BOUND"))
		}
		var input struct {
			Inputs [][]float64 `json:"inputs"`
			Micro  int         `json:"micro_batch_size"`
		}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&input); err != nil {
			return fail(errors.New("MEGATRON_INPUT_INVALID"))
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return fail(errors.New("MEGATRON_INPUT_INVALID"))
		}
		proof, err := a.Plan(ctx, input.Inputs, input.Micro)
		if err != nil {
			return fail(err)
		}
		encoded, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		result.Status = "ok"
		result.Metadata["megatron_batch_json"] = string(encoded)
		return result, nil
	})
}
