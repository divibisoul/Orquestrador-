package learning

import (
	"context"
	"errors"
	"testing"
)

func TestMeasuredCaseOnlyOnceForExactNativeReplay(t *testing.T) {
	m := guardMachine(t, nil)
	var cases []LearningCaseObservation
	m.SetLearningCaseObserver(func(x LearningCaseObservation) { cases = append(cases, x) })
	e := sampleFeedback()
	e.Input = make([]float64, 8)
	e.TargetVector = make([]float64, 8)
	if err := m.Learn(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 0 {
		t.Fatal("no preventive evidence yet")
	}
	if err := m.Learn(context.Background(), e); !errors.Is(err, ErrLearningAlreadyApplied) {
		t.Fatal(err)
	}
	if len(cases) != 1 {
		t.Fatal(cases)
	}
	c := cases[0]
	if c.AppliedAfter.Steps != c.AppliedBefore.Steps+1 || c.AppliedAfter.Attempts != c.AppliedBefore.Attempts+1 || c.ReplayBefore != c.ReplayAfter || c.ReplayBefore != c.AppliedAfter || c.AppliedAfter.Weight != .65 {
		t.Fatal(c)
	}
	if err := m.Learn(context.Background(), e); !errors.Is(err, ErrLearningAlreadyApplied) {
		t.Fatal(err)
	}
	if len(cases) != 1 {
		t.Fatal("duplicate report")
	}
}
func TestMeasuredCaseNeverReportsUnconfirmedOrChangedState(t *testing.T) {
	m := guardMachine(t, &failingLearningStore{})
	count := 0
	m.SetLearningCaseObserver(func(LearningCaseObservation) { count++ })
	e := sampleFeedback()
	e.Input = make([]float64, 8)
	e.TargetVector = make([]float64, 8)
	if err := m.Learn(context.Background(), e); err == nil {
		t.Fatal("missing error")
	}
	_ = m.Learn(context.Background(), e)
	if count != 0 {
		t.Fatal("uncertain case")
	}
	m = guardMachine(t, nil)
	m.SetLearningCaseObserver(func(LearningCaseObservation) { count++ })
	if err := m.Learn(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	other := e
	other.ID = "other"
	other.CorrelationID = "other"
	if err := m.Learn(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	_ = m.Learn(context.Background(), e)
	if count != 0 {
		t.Fatal("intervening mutation rendered comparison ambiguous")
	}
}
