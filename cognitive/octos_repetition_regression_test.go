package cognitive

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"github.com/divibisoul/Orquestrador-/prefrontal"
)

// Contract fixture, not a live Mesh proof. The real signed N06 process is a
// separate test. Each call returns a distinct response ID and observed payload.
type octosFixturePeer struct {
	calls   int
	results []string
}

func (p *octosFixturePeer) ConfiguredPeers() []PeerDescriptor {
	return []PeerDescriptor{{Nucleus: "N06"}}
}
func (p *octosFixturePeer) Discover(context.Context, string) (map[string]any, error) {
	return map[string]any{"executableCapabilities": []any{"support.context"}}, nil
}
func (p *octosFixturePeer) CallBestDynamic(_ context.Context, capability string, _ map[string]any, corr string) (map[string]any, string, error) {
	value := p.results[p.calls%len(p.results)]
	p.calls++
	return map[string]any{"id": fmt.Sprintf("fixture-response-%d", p.calls), "kind": "response", "source": "N06", "target": "N07", "capability": capability, "correlationId": corr, "payload": map[string]any{"state": value}}, "N06", nil
}
func TestOctosLoopObservedResultReviewIsAdvisory(t *testing.T) {
	if os.Getenv("N07_OCTOS_PROGRESS_BIN") == "" {
		t.Skip("verified native Octos artifact required")
	}
	cfg := DefaultConfig()
	cortex, err := prefrontal.New(0.5, 64)
	if err != nil {
		t.Fatal(err)
	}
	p := &octosFixturePeer{results: []string{"one", "two", "three", "three", "three", "three"}}
	loop, err := Build(cfg, cortex, p, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	g := Goal{ID: "fixture-a", Objective: "observe read-only context", CorrelationID: "fixture-a", Capabilities: []string{"support.context", "support.context", "support.context", "support.context", "support.context", "support.context"}, Input: map[string]any{"query": "same"}, Impact: 0.5}
	observations, err := loop.RunPlanned(context.Background(), g)
	if err != nil {
		t.Fatal(err)
	}
	if len(observations) != 6 || p.calls != 6 {
		t.Fatalf("altered execution: observations=%d calls=%d", len(observations), p.calls)
	}
	for i, obs := range observations {
		b, _ := json.Marshal(obs)
		var fields map[string]any
		_ = json.Unmarshal(b, &fields)
		proof, _ := fields["octos_progress"].(map[string]any)
		want := "NO_REPETITION_SIGNAL"
		if i == 4 {
			want = "REPEATED_RESULT_REVIEW"
		}
		if !obs.OK || proof["status"] != want {
			t.Fatalf("observed step %d: want %s, got %+v", i, want, fields)
		}
	}
	// Same result triple must not carry state across independent Goal runs.
	g.ID = "fixture-b"
	g.CorrelationID = "fixture-b"
	g.Capabilities = g.Capabilities[:2]
	observations, err = loop.Run(context.Background(), g)
	if err != nil || len(observations) != 2 {
		t.Fatalf("second goal: %v", err)
	}
	for _, obs := range observations {
		b, _ := json.Marshal(obs)
		var fields map[string]any
		_ = json.Unmarshal(b, &fields)
		proof, _ := fields["octos_progress"].(map[string]any)
		if proof["status"] != "NO_REPETITION_SIGNAL" {
			t.Fatal("scope leaked")
		}
	}
}
