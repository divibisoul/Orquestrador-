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

const CUDAOxideLayoutOperation = "mesh.supergpu.layout.audit@1.0.0"

func RegisterCUDAOxideLayout(e *Engine, a *supergpu.CUDAOxideLayout) error {
	if e == nil {
		return errors.New("CUDA_OXIDE_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(CUDAOxideLayoutOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.supergpu.cuda-oxide", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "HOST_ONLY_LAYOUT_NO_GPU_EXECUTION"}}
		fail := func(err error) (protocol.Result, error) { result.Error = err.Error(); return result, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("CUDA_OXIDE_PEER_INVALID"))
		}
		raw := m.Metadata["cuda_layout_json"]
		if len(raw) > 262144 {
			return fail(errors.New("CUDA_OXIDE_INPUT_BOUND"))
		}
		var in struct {
			Matrix [][]float64 `json:"matrix"`
			Layout string      `json:"layout"`
		}
		dec := json.NewDecoder(strings.NewReader(raw))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			return fail(errors.New("CUDA_OXIDE_INPUT_INVALID"))
		}
		var extra any
		if err := dec.Decode(&extra); err != io.EOF {
			return fail(errors.New("CUDA_OXIDE_INPUT_INVALID"))
		}
		v, err := a.Layout(ctx, in.Matrix, in.Layout)
		if err != nil {
			return fail(err)
		}
		encoded, err := json.Marshal(v)
		if err != nil || len(encoded) > 262144 {
			return fail(errors.New("CUDA_OXIDE_RECEIPT_BOUND"))
		}
		result.Status = "ok"
		result.Metadata["cuda_layout_json"] = string(encoded)
		return result, nil
	})
}
