package octacore

import (
	"context"
	"os"
	"strings"
	"testing"
)

func TestLiveBijuxPreflight(t *testing.T) {
	path, digest := os.Getenv("SOUL_BIJUX_TEST_BINARY"), os.Getenv("SOUL_BIJUX_TEST_SHA256")
	if path == "" || digest == "" {
		t.Skip("real recovered native binary required")
	}
	gate, err := NewBijuxPreflight(path, digest)
	if err != nil {
		t.Fatal(err)
	}
	s := newTestScheduler(t)
	s.cfg.BijuxPreflight = gate
	groupA, groupB := "a", "b"
	received := make(chan Result, 4)
	s.setPublisher(func(_ context.Context, ev VagusEnvelope) error {
		if ev.Type == "gpu.result" {
			received <- ev.Payload["result"].(Result)
		}
		return nil
	})
	valid := []Job{job("first", G7, G7, &groupA, nil), job("second", G7, G7, &groupB, &groupA)}
	results := s.executePlan(context.Background(), valid)
	for _, r := range results {
		if !r.OK || r.PlanEvidence == nil || r.PlanEvidence.SourcePin != BijuxSourcePin {
			t.Fatalf("valid real plan failed: %+v", r)
		}
	}
	if results[0].PlanEvidence.GraphFingerprint != results[1].PlanEvidence.GraphFingerprint {
		t.Fatal("different graph identity")
	}
	for i := 0; i < 2; i++ {
		select {
		case result := <-received:
			if result.PlanEvidence == nil {
				t.Fatal("Vagus result lacked native plan proof")
			}
		default:
			t.Fatal("missing result event")
		}
	}
	events := 0
	s.setPublisher(func(_ context.Context, _ VagusEnvelope) error { events++; return nil })
	invalid := []Job{job("independent", G7, G7, nil, nil), job("cyclic-a", G7, G7, &groupA, &groupB), job("cyclic-b", G7, G7, &groupB, &groupA)}
	if _, err := gate.Plan(context.Background(), invalid); err == nil {
		t.Fatal("native planner accepted cycle")
	}
	results = s.executePlan(context.Background(), invalid)
	for _, r := range results {
		if r.OK || r.Error == nil || r.Error.Code != "GRAPH_PREFLIGHT_REJECTED" {
			t.Fatalf("cyclic batch accepted: %+v", r)
		}
	}
	if events != 0 {
		t.Fatalf("cycle led to %d actual effects", events)
	}
	if _, err = NewBijuxPreflight(path, "not-a-real-digest"); err == nil {
		t.Fatal("wrong binary digest accepted")
	}
}

func TestBijuxProjectionKeepsPayloadOutsideNativePlanner(t *testing.T) {
	group := "group"
	a, b := job("private-job-1", G7, G7, &group, nil), job("private-job-2", G7, G7, nil, &group)
	a.Payload["secret_marker"] = "never-send-to-planner"
	raw, deps, err := bijuxProjection([]Job{a, b})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) == "" || !equalStrings(deps["job-0001"], []string{"job-0000"}) {
		t.Fatalf("missing dependency: %v", deps)
	}
	for _, forbidden := range []string{"never-send-to-planner", "private-job-", "corr-private", "group"} {
		if strings.Contains(string(raw), forbidden) {
			t.Fatalf("unexpected raw data in native planner graph: %s", forbidden)
		}
	}
	if _, _, err = bijuxProjection([]Job{a, a}); err == nil {
		t.Fatal("duplicate job identities accepted")
	}
}
