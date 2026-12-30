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

const SGLangPrefixOperation = "mesh.inference.prefix.audit@1.0.0"

func RegisterSGLangPrefix(e *Engine, a *supergpu.SGLangPrefix) error {
	if e == nil {
		return errors.New("SGLANG_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(SGLangPrefixOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.inference.sglang", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "scope": "READ_ONLY_CALLER_PREFIX_COMPARISON"}}
		fail := func(err error) (protocol.Result, error) { result.Error = err.Error(); return result, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("SGLANG_PEER_INVALID"))
		}
		raw := m.Metadata["sglang_prefix_json"]
		if len(raw) > 131072 {
			return fail(errors.New("SGLANG_INPUT_BOUND"))
		}
		var in supergpu.SGLangPrefixRequest
		d := json.NewDecoder(strings.NewReader(raw))
		d.DisallowUnknownFields()
		if err := d.Decode(&in); err != nil {
			return fail(errors.New("SGLANG_INPUT_INVALID"))
		}
		var extra any
		if err := d.Decode(&extra); err != io.EOF {
			return fail(errors.New("SGLANG_INPUT_INVALID"))
		}
		proof, err := a.Audit(ctx, in)
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		result.Status = "ok"
		result.Metadata["sglang_prefix_json"] = string(out)
		return result, nil
	})
}
