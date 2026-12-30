package learning

import (
	"context"
	"errors"
	"fmt"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"testing"
	"time"
)

type failingLearningStore struct{ writes int }

func (s *failingLearningStore) RecordLearning(context.Context, PersistedExperience) error {
	s.writes++
	return errors.New("fixture storage unavailable")
}
func (s *failingLearningStore) LoadLearning(context.Context, int) ([]PersistedExperience, error) {
	return nil, nil
}
func guardMachine(t *testing.T, store Store) *Machine {
	t.Helper()
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	m, e := New(n, c, store)
	if e != nil {
		t.Fatal(e)
	}
	return m
}
func sampleFeedback() Experience {
	return Experience{ID: "id-1", TraceID: "trace-1", CorrelationID: "corr-1", Source: "N02", Target: "N07", Capability: "neural.forward", EventType: EventFeedback, Reward: 1, Confidence: 1, Outcome: "success", Provenance: "fixture"}
}
func TestLearningReplayMustNotRepeatEffectAfterUnconfirmedPersistence(t *testing.T) {
	s := &failingLearningStore{}
	m := guardMachine(t, s)
	exp := sampleFeedback()
	if e := m.Feedback(context.Background(), exp); e == nil {
		t.Fatal("storage failure not detected")
	}
	before := m.Snapshot()
	if e := m.Feedback(context.Background(), exp); e == nil {
		t.Fatal("ambiguous persistence must not be silently accepted")
	}
	after := m.Snapshot()
	if before.Experiences != after.Experiences || s.writes != 1 || before.Routes["N02->N07:neural.forward"].Weight != after.Routes["N02->N07:neural.forward"].Weight {
		t.Fatalf("retry repeated a learning effect: before=%v after=%v writes=%d", before, after, s.writes)
	}
}
func TestSandhiExactRetryAndConflictingFact(t *testing.T) {
	m := guardMachine(t, nil)
	ctx := context.Background()
	e := sampleFeedback()
	if err := m.Feedback(ctx, e); err != nil {
		t.Fatal(err)
	}
	if err := m.Feedback(ctx, e); !errors.Is(err, ErrLearningAlreadyApplied) {
		t.Fatal("exact replay", err)
	}
	e.Reward = -1
	if err := m.Feedback(ctx, e); !errors.Is(err, ErrLearningIdentityConflict) {
		t.Fatal("conflicting replay", err)
	}
	if m.Snapshot().Experiences != 1 || m.Weight("N02", "N07", "neural.forward") != .65 {
		t.Fatal(m.Snapshot())
	}
}
func TestSandhiSupervisedNoRepeat(t *testing.T) {
	m := guardMachine(t, nil)
	ctx := context.Background()
	e := sampleFeedback()
	e.EventType = EventSupervised
	e.Input = make([]float64, 8)
	e.TargetVector = make([]float64, 8)
	if err := m.Learn(ctx, e); err != nil {
		t.Fatal(err)
	}
	if err := m.Learn(ctx, e); !errors.Is(err, ErrLearningAlreadyApplied) {
		t.Fatal(err)
	}
	if m.neural.Parameters()["learning_steps"] != uint64(1) || m.Snapshot().Supervised != 1 {
		t.Fatal(m.neural.Parameters(), m.Snapshot())
	}
}
func TestSandhiInFlightAndUnconfirmedRemainBounded(t *testing.T) {
	g := newSandhiGuard()
	now := g.now()
	g.now = func() time.Time { return now }
	e := sampleFeedback()
	finish, err := g.reserve(e)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.reserve(e); !errors.Is(err, ErrLearningInFlight) {
		t.Fatal(err)
	}
	finish("uncertain")
	now = now.Add(24 * time.Hour)
	if _, err := g.reserve(e); !errors.Is(err, ErrLearningUnconfirmed) {
		t.Fatal(err)
	}
	for i := 0; i < sandhiCapacity-1; i++ {
		g.entries[sandhiKey{ID: fmt.Sprint(i)}] = sandhiEntry{state: "uncertain"}
	}
	e.ID = "new"
	if _, err := g.reserve(e); !errors.Is(err, ErrLearningCapacity) {
		t.Fatal(err)
	}
}
