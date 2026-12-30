package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/agentarsenal"
	"github.com/divibisoul/Orquestrador-/protocol"
)

const ECCLineageOperation = "agent.arsenal.ecc.lineage.verify@1.0.0"

func RegisterECCLineage(e *Engine, c *agentarsenal.ECCLineage) error {
	if e == nil {
		return errors.New("engine is required")
	}
	if !c.Configured() {
		return nil
	}
	return e.Register(ECCLineageOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		if !isFederatedNucleus(m.Source) {
			return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal.ECC", Target: m.Source, Status: "blocked", Error: "ECC_LINEAGE_PEER_INVALID"}, errors.New("ECC_LINEAGE_PEER_INVALID")
		}
		receipt, err := c.Verify(ctx, []byte(m.Metadata["ecc_lineage_json"]))
		raw, _ := json.Marshal(receipt)
		out := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal.ECC", Target: m.Source, Status: "ok", Metadata: map[string]string{"ecc_lineage_receipt_json": string(raw), "native_owner": "N07", "source_pin": agentarsenal.ECCLineagePin, "scope": "READ_ONLY_METADATA_ALIGNMENT"}}
		if err != nil {
			out.Status = "blocked"
			out.Error = err.Error()
		} else if receipt["lineage_valid"] != true {
			out.Status = "blocked"
		}
		return out, err
	})
}
