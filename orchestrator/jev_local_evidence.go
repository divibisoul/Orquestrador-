package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/jev"
	"github.com/divibisoul/Orquestrador-/protocol"
)

func RegisterJevLocalEvidence(e *Engine, c *jev.LocalEvidence) error {
	if c == nil {
		return nil
	}
	if e == nil {
		return errors.New("engine is required")
	}
	if c.GuardrailConfigured() {
		if err := e.Register("jev.guardrail.validate@1.0.0", func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
			p, err := c.Validate(ctx, []byte(m.Metadata["jev_contract_json"]))
			raw, _ := json.Marshal(p)
			result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.JEV", Target: m.Source, Status: "ok", Metadata: map[string]string{"jev_evidence_json": string(raw), "provider_execution": "NOT_EXECUTED", "native_owner": "JEV", "gateway": "N07"}}
			if err != nil {
				result.Status = "blocked"
				result.Error = err.Error()
			}
			return result, err
		}); err != nil {
			return err
		}
	}
	if c.CatalogConfigured() {
		if err := e.Register("jev.catalog.describe@1.0.0", func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
			p, err := c.Catalog(ctx)
			raw, _ := json.Marshal(p)
			result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.JEV", Target: m.Source, Status: "ok", Metadata: map[string]string{"jev_catalog_json": string(raw), "provider_execution": "NOT_EXECUTED", "native_owner": "JEV", "gateway": "N07"}}
			if err != nil {
				result.Status = "blocked"
				result.Error = err.Error()
			}
			return result, err
		}); err != nil {
			return err
		}
	}
	return nil
}
