package orchestrator

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/protocol"
	"testing"
	"time"
)

func TestLocalAgentFruitInheritance(t *testing.T) {
	calls := 0
	s := newLocalAgentFruit(func(_ context.Context, mode string, a, b int) (localAgentReceipt, error) {
		calls++
		return localAgentReceipt{Mode: mode, Value: a + b, InputTokens: 3, OutputTokens: 2, Steps: 2, Pin: localAgentPin, Model: "local-qwen", State: "success"}, nil
	})
	send := func(source, corr, raw string) (localAgentFruit, error) {
		m := protocol.NewMessage(source, "N07", "command", LocalAgentFruitOperation, nil)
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
	if e != nil || parent.Receipt.Value != 7 {
		t.Fatal(parent, e)
	}
	if _, e = send("N02", "wrong", `{"mode":"consume","parent_fruit":"`+parent.FruitID+`"}`); e == nil {
		t.Fatal("wrong consumer")
	}
	if _, e = send("N06", "self", `{"mode":"consume","parent_fruit":"`+parent.FruitID+`"}`); e == nil {
		t.Fatal("self")
	}
	child, e := send("N03", "child", `{"mode":"consume","parent_fruit":"`+parent.FruitID+`"}`)
	if e != nil || child.Receipt.Value != 8 || child.Parent != parent.FruitID || child.Input != 7 {
		t.Fatal(child, e)
	}
	if _, e = send("N03", "replay", `{"mode":"consume","parent_fruit":"`+parent.FruitID+`"}`); e == nil {
		t.Fatal("replay")
	}
	if _, e = send("N06", "parent", `{"mode":"produce","a":3,"b":4,"consumer":"N03"}`); e == nil {
		t.Fatal("duplicate")
	}
	if calls != 2 {
		t.Fatal(calls)
	}
	s.now = func() time.Time { return time.Now().Add(10 * time.Minute) }
	if _, e = send("N03", "expired", `{"mode":"consume","parent_fruit":"`+child.FruitID+`"}`); e == nil {
		t.Fatal("expired")
	}
}
