package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

const LettaArchiveOperation = "mesh.memory.letta.archive.audit@1.0.0"

func RegisterLettaArchive(e *Engine, a *supergpu.LettaArchive) error {
	if e == nil {
		return errors.New("LETTA_ARCHIVE_RUNTIME_UNAVAILABLE")
	}
	if !a.Configured() {
		return nil
	}
	return e.Register(LettaArchiveOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		r := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.memory.letta.archive", Target: m.Source, Status: "blocked", Metadata: map[string]string{"native_owner": "N07", "semantic_owner": "N06", "persistence_owner": "SARA", "scope": "READ_ONLY_ARCHIVE_VIRTUAL_MARKDOWN"}}
		fail := func(err error) (protocol.Result, error) { r.Error = err.Error(); return r, err }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("LETTA_ARCHIVE_PEER_INVALID"))
		}
		proof, err := a.Audit(ctx, json.RawMessage(m.Metadata["letta_archive_json"]))
		if err != nil {
			return fail(err)
		}
		out, err := json.Marshal(proof)
		if err != nil {
			return fail(err)
		}
		r.Status = "ok"
		r.Metadata["letta_archive_json"] = string(out)
		return r, nil
	})
}
