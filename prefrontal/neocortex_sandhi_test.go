package prefrontal

import (
	"context"
	"math"
	"testing"

	"github.com/divibisoul/Orquestrador-/neural"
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

func TestSandhiNativeNeuralSignal(t *testing.T) {
	// Real repository-owned Network, not a mocked provider. No MESH or model
	// service is invoked: this proves only the local neural→Cortex boundary.
	network, err := neural.New(2, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	if err := network.AddEdge(0, 1, 0.5); err != nil {
		t.Fatal(err)
	}
	cortex, err := New(0.1, 2)
	if err != nil {
		t.Fatal(err)
	}
	n, err := NewNeocortex(cortex, network)
	if err != nil {
		t.Fatal(err)
	}
	candidate, err := n.Evaluate(context.Background(), "native-neural", []float64{1, 2}, 0, 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if candidate.Context["neural_dimensions"] != 2 || candidate.Utility <= 0 {
		t.Fatalf("invalid native observation: %+v", candidate)
	}
	decision, err := n.Commit(candidate, "native network observation")
	if err != nil || !decision.Committed || decision.ID != "native-neural" {
		t.Fatalf("decision failed: %+v %v", decision, err)
	}
	t.Logf("actual neural dimensions=%v utility=%.9f committed=%t", candidate.Context["neural_dimensions"], candidate.Utility, decision.Committed)
}
