package octacore

import (
	"context"
	"sync/atomic"
	"testing"
)

// FPLR: no job admission or Vagus execution events if any graph component is invalid.
func TestBatchGraphPreflightRejectsBeforeAnyEffect(t *testing.T) {
	a, b, missing := "a", "b", "missing"
	cases := map[string][]Job{
		"residual-cycle":   {job("independent", G7, G7, nil, nil), job("a", G7, G7, &a, &b), job("b", G7, G7, &b, &a)},
		"missing-producer": {job("independent", G7, G7, nil, nil), job("missing", G7, G7, nil, &missing)},
		"duplicate-id":     {job("duplicate", G7, G7, nil, nil), job("duplicate", G7, G7, nil, nil)},
	}
	for label, jobs := range cases {
		t.Run(label, func(t *testing.T) {
			s := newTestScheduler(t)
			var events atomic.Int32
			s.setPublisher(func(_ context.Context, _ VagusEnvelope) error { events.Add(1); return nil })
			got := s.executePlan(context.Background(), jobs)
			if len(got) != len(jobs) {
				t.Fatalf("lost job results: %d/%d", len(got), len(jobs))
			}
			if events.Load() != 0 {
				t.Fatalf("invalid graph caused %d Vagus events", events.Load())
			}
			for _, res := range got {
				if res.OK || res.Error == nil || res.Error.Code != "GRAPH_PREFLIGHT_REJECTED" {
					t.Fatalf("invalid graph result: %+v", res)
				}
			}
		})
	}
}
func TestBatchGraphPreflightValidDAGPreservesEffects(t *testing.T) {
	s := newTestScheduler(t)
	group := "producer"
	var effects atomic.Int32
	s.setPublisher(func(_ context.Context, e VagusEnvelope) error {
		if e.Type == "gpu.result" {
			effects.Add(1)
		}
		return nil
	})
	batch := []Job{job("p1", G7, G7, &group, nil), job("p2", G7, G7, &group, nil), job("consumer", G7, G7, nil, &group)}
	got := s.executePlan(context.Background(), batch)
	if len(got) != 3 || effects.Load() != 3 {
		t.Fatalf("valid graph lost effects %d: %+v", effects.Load(), got)
	}
	for _, r := range got {
		if !r.OK {
			t.Fatalf("valid graph rejected: %+v", r)
		}
	}
}

// Compare the linear group-counter validator with a direct simulation of the
// existing scheduler frontier for all 3-job group/barrier arrangements.
func TestGraphPreflightEquivalentToSchedulerFrontier(t *testing.T) {
	a, b := "A", "B"
	options := []*string{nil, &a, &b}
	for mask := 0; mask < 729; mask++ {
		code := mask
		jobs := make([]Job, 3)
		for i := range jobs {
			g := options[code%3]
			code /= 3
			barrier := options[code%3]
			code /= 3
			jobs[i] = job(string(rune('a'+i)), G7, G7, g, barrier)
		}
		missing := false
		for i, j := range jobs {
			if j.Barrier == nil {
				continue
			}
			found := false
			for k, p := range jobs {
				if i != k && p.ParallelGroup != nil && *p.ParallelGroup == *j.Barrier {
					found = true
				}
			}
			if !found {
				missing = true
			}
		}
		pending := map[int]Job{0: jobs[0], 1: jobs[1], 2: jobs[2]}
		for len(pending) > 0 {
			ready := []int{}
			for i, j := range pending {
				if barrierReady(i, j, pending) {
					ready = append(ready, i)
				}
			}
			if len(ready) == 0 {
				break
			}
			for _, i := range ready {
				delete(pending, i)
			}
		}
		want := !missing && len(pending) == 0
		got := validateBatchGraph(jobs) == nil
		if want != got {
			t.Fatalf("arrangement %d want valid=%v got=%v", mask, want, got)
		}
	}
}
