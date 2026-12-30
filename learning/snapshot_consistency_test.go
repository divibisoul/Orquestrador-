package learning

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

func TestConcurrentRouteSnapshotConsistency(t *testing.T) {
	m := &Machine{routes: map[string]RouteState{}, learningRate: .15}
	var w sync.WaitGroup
	start := make(chan struct{})
	w.Add(1)
	go func() {
		defer w.Done()
		<-start
		for i := 0; i < 3500; i++ {
			m.updateRoute(Experience{Source: "N07", Target: "N06", Capability: fmt.Sprint(i % 180), Reward: 1, Confidence: 1})
			runtime.Gosched()
		}
	}()
	close(start)
	mismatch := false
	for i := 0; i < 3500; i++ {
		s := m.Snapshot()
		if s.LearnedRoutes != len(s.Routes) {
			mismatch = true
			break
		}
		runtime.Gosched()
	}
	w.Wait()
	if mismatch {
		t.Fatal("route count and map are from different snapshots")
	}
}

func TestRouteSnapshotCannotMutateOwnerState(t *testing.T) {
	m := &Machine{routes: map[string]RouteState{}, learningRate: .15}
	m.updateRoute(Experience{Source: "N07", Target: "N06", Capability: "scope", Reward: 1, Confidence: 1})
	before := m.Snapshot()
	key := routeKey("N07", "N06", "scope")
	if before.LearnedRoutes != 1 || before.Routes[key].Attempts != 1 {
		t.Fatalf("baseline: %+v", before)
	}
	m.updateRoute(Experience{Source: "N07", Target: "N06", Capability: "scope", Reward: -1, Confidence: 1})
	if before.Routes[key].Attempts != 1 {
		t.Fatal("snapshot changed after new native effect")
	}
	delete(before.Routes, key)
	after := m.Snapshot()
	if after.LearnedRoutes != 1 || after.Routes[key].Attempts != 2 {
		t.Fatalf("caller modified owner: %+v", after)
	}
}
