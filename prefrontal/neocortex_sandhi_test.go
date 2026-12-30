package prefrontal

import (
	"context"
	"math"
	"testing"
)

type sandhiSignalProvider struct {
	signal []float64
}

func (p sandhiSignalProvider) Forward(context.Context, []float64) ([]float64, error) {
	return p.signal, nil
}

func TestSandhiNeocortexSignalBoundary(t *testing.T) {
	for _, tc := range []struct {
		name   string
		signal []float64
	}{
		{"nil", nil},
		{"empty", []float64{}},
		{"nan", []float64{math.NaN()}},
		{"infinite", []float64{math.Inf(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := New(0.1, 2)
			if err != nil { t.Fatal(err) }
			n, err := NewNeocortex(c, sandhiSignalProvider{signal: tc.signal})
			if err != nil { t.Fatal(err) }
			// Urgency must not substitute for missing/invalid neural evidence.
			candidate, err := n.Evaluate(context.Background(), "sandhi", []float64{1}, 0, 0, 10, 0)
			if err == nil { t.Fatalf("invalid signal accepted as candidate: %+v", candidate) }
			if len(c.Recall(0)) != 0 { t.Fatal("unexpected committed decision") }
		})
	}
	c, err := New(0.1, 2)
	if err != nil { t.Fatal(err) }
	n, err := NewNeocortex(c, sandhiSignalProvider{signal: []float64{1, 2}})
	if err != nil { t.Fatal(err) }
	if _, err := n.Evaluate(context.Background(), "valid", []float64{1}, 0, 0, 0, 0); err != nil {
		t.Fatalf("finite signal rejected: %v", err)
	}
}
