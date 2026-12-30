package cognitive

import (
	"context"
	"testing"
)

func TestNativeOctosProgressProjection(t *testing.T) {
	a := octosFromEnv()
	if a == nil {
		t.Skip("native Octos binary required")
	}
	tracker := a.newTracker()
	step := Step{Capability: "support.context", CorrelationID: "scope", Payload: map[string]any{"query": "same"}}
	obs := Observation{OK: true, Peer: "N06"}
	// Contract-level fixture only: same args but changing actual-result field,
	// followed by three equal results in the same scope.
	for i, v := range []string{"one", "two", "three", "three", "three", "three"} {
		envelope := map[string]any{"payload": map[string]any{"state": v}, "id": string(rune('a' + i)), "kind": "response", "source": "N06", "target": "N07", "correlationId": "scope", "capability": step.Capability}
		p := tracker.observe(context.Background(), step, obs, envelope)
		want := "NO_REPETITION_SIGNAL"
		if i == 4 {
			want = "REPEATED_RESULT_REVIEW"
		}
		if p.Status != want {
			t.Fatalf("step %d: got %s want %s", i, p.Status, want)
		}
	}
	if a.newTracker().count != 0 {
		t.Fatal("scope leaked")
	}
	old := a.digest
	a.digest = "bad"
	defer func() { a.digest = old }()
	p := tracker.observe(context.Background(), step, obs, map[string]any{"payload": map[string]any{"state": "three"}, "id": "g", "kind": "response", "source": "N06", "target": "N07", "correlationId": "scope", "capability": step.Capability})
	if p.Status != "UNCONFIRMED" {
		t.Fatalf("bad native digest: %s", p.Status)
	}
}
