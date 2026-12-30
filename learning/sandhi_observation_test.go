package learning

import (
	"context"
	"errors"
	"testing"
)

func TestNativeLearningObservationOnlyAfterApplied(t *testing.T) {
	m := guardMachine(t, nil)
	var observations []SandhiObservation
	m.SetSandhiObserver(func(o SandhiObservation) { observations = append(observations, o) })
	exp := sampleFeedback()
	if e := m.Feedback(context.Background(), exp); e != nil {
		t.Fatal(e)
	}
	if len(observations) != 1 || m.Snapshot().Feedback != 1 {
		t.Fatal(observations, m.Snapshot())
	}
	o := observations[0]
	if o.Operation != "learning.feedback@1.0.0" || o.CorrelationID != exp.CorrelationID || o.InputHash == o.ValidationHash || o.InputHash == o.EffectHash || o.ValidationHash == o.EffectHash {
		t.Fatal(o)
	}
	if m.Feedback(context.Background(), exp) == nil {
		t.Fatal("repeat accepted")
	}
	exp.Reward = -1
	if m.Feedback(context.Background(), exp) == nil {
		t.Fatal("conflict accepted")
	}
	exp.ID = "invalid"
	exp.Confidence = 2
	if m.Feedback(context.Background(), exp) == nil {
		t.Fatal("invalid accepted")
	}
	if len(observations) != 1 || m.Snapshot().Feedback != 1 {
		t.Fatal(observations, m.Snapshot())
	}
	exp = sampleFeedback()
	exp.ID = "learn-2"
	exp.CorrelationID = "corr-2"
	exp.EventType = EventSupervised
	exp.Input = make([]float64, 8)
	exp.TargetVector = make([]float64, 8)
	if e := m.Learn(context.Background(), exp); e != nil {
		t.Fatal(e)
	}
	if len(observations) != 2 || observations[1].Operation != "neural.learn@1.0.0" || m.Snapshot().Supervised != 1 {
		t.Fatal(observations, m.Snapshot())
	}
}
func TestUnconfirmedNativeEffectNeverObservedAsFruit(t *testing.T) {
	m := guardMachine(t, &failingLearningStore{})
	count := 0
	m.SetSandhiObserver(func(SandhiObservation) { count++ })
	if e := m.Feedback(context.Background(), sampleFeedback()); e == nil {
		t.Fatal("expected store failure")
	}
	if count != 0 {
		t.Fatal("uncertain effect emitted")
	}
}
func TestObservationReplayPreflightEvidenceMayChangeWithoutRepeatingLearning(t *testing.T) {
	m := guardMachine(t, nil)
	exp := sampleFeedback()
	exp.Metadata = map[string]string{"soul_field_snapshot_json": "generated-time-1", "soul_field_discovery_state": "PARTIAL", "custom_input": "stable"}
	if e := m.Feedback(context.Background(), exp); e != nil {
		t.Fatal(e)
	}
	exp.Metadata["soul_field_snapshot_json"] = "generated-time-2"
	if e := m.Feedback(context.Background(), exp); !errors.Is(e, ErrLearningAlreadyApplied) {
		t.Fatal(e)
	}
	exp.Metadata["custom_input"] = "changed"
	if e := m.Feedback(context.Background(), exp); !errors.Is(e, ErrLearningIdentityConflict) {
		t.Fatal(e)
	}
	if m.Snapshot().Feedback != 1 {
		t.Fatal(m.Snapshot())
	}
}
