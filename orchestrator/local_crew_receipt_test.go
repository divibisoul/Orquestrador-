package orchestrator

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/protocol"
	"testing"
)

func TestNativeCrewReceiptUsesOnlyServerOwnedPair(t *testing.T) {
	s := newLocalAgentFruit(func(_ context.Context, mode string, a, b int) (localAgentReceipt, error) {
		return localAgentReceipt{Mode: mode, Value: a + b, InputTokens: 4, OutputTokens: 2, Steps: 2, Pin: localAgentPin, Model: "local-qwen", State: "success"}, nil
	})
	calls := 0
	s.audit = func(_ context.Context, r []crewReceiptInput) (crewAuditReceipt, error) {
		calls++
		if len(r) != 2 || r[0].Value != 7 || r[1].Value != 8 || r[0].Agent != "N06" || r[1].Agent != "N03" {
			t.Fatal(r)
		}
		return crewAuditReceipt{SourcePin: crewCurrentPin, HistoricalPin: crewHistoricalPin, TaskCount: 2, PromptTokens: 8, CompletionTokens: 4, TotalTokens: 12, SuccessfulRequests: 2, Scope: crewAuditScope}, nil
	}
	send := func(src, corr, raw string) (localAgentFruit, error) {
		m := protocol.NewMessage(src, "N07", "command", LocalAgentFruitOperation, nil)
		m.CorrelationID = corr
		m.Metadata["local_agent_json"] = raw
		r, e := s.handle(context.Background(), m)
		var f localAgentFruit
		if e == nil {
			if e = json.Unmarshal([]byte(r.Metadata["local_agent_json"]), &f); e != nil {
				t.Fatal(e)
			}
		}
		return f, e
	}
	parent, e := send("N06", "parent", `{"mode":"produce","a":3,"b":4,"consumer":"N03"}`)
	if e != nil {
		t.Fatal(e)
	}
	child, e := send("N03", "child", `{"mode":"consume","parent_fruit":"`+parent.FruitID+`"}`)
	if e != nil {
		t.Fatal(e)
	}
	audit := func(src, corr, raw string) (protocol.Result, error) {
		m := protocol.NewMessage(src, "N07", "command", LocalCrewReceiptAuditOperation, nil)
		m.CorrelationID = corr
		m.Metadata["crew_receipt_json"] = raw
		return s.handleAudit(context.Background(), m)
	}
	raw := `{"child_fruit":"` + child.FruitID + `"}`
	if _, e = audit("N02", "wrong", raw); e == nil {
		t.Fatal("unrelated caller")
	}
	if _, e = audit("N06", "wrong-parent", `{"child_fruit":"`+parent.FruitID+`"}`); e == nil {
		t.Fatal("not completed pair")
	}
	if _, e = audit("N03", "forged", `{"child_fruit":"`+child.FruitID+`","value":999}`); e == nil {
		t.Fatal("caller supplied output")
	}
	result, e := audit("N06", "valid", raw)
	if e != nil || result.Status != "ok" {
		t.Fatal(result, e)
	}
	if _, e = audit("N06", "valid", raw); e == nil {
		t.Fatal("repeated correlation")
	}
	if calls != 1 {
		t.Fatal(calls)
	}
	if !s.records[parent.FruitID].consumed || s.records[child.FruitID].consumed {
		t.Fatal("audit mutated inheritance")
	}
}

func TestExistingArsenalOwnsOptionalReceiptOperations(t *testing.T) {
	for _, a := range N07Agents() {
		if a.ID == "n07.agent-arsenal" {
			if len(a.OptionalCapabilities) != 4 || a.OptionalCapabilities[0] != LocalAgentFruitOperation || a.OptionalCapabilities[1] != LocalCrewReceiptAuditOperation || a.OptionalCapabilities[2] != RufloRegistryAuditOperation || a.OptionalCapabilities[3] != ECCLineageOperation {
				t.Fatal(a)
			}
			for _, c := range a.Capabilities {
				if c == LocalAgentFruitOperation || c == LocalCrewReceiptAuditOperation {
					t.Fatal("optional advertised as unconditional")
				}
			}
			return
		}
	}
	t.Fatal("native authority missing")
}
