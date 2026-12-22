package rgo

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

type fakeSink struct{ called bool }

func (f *fakeSink) RGOIngest(_ context.Context, env Envelope) (map[string]any, error) {
	f.called = true
	return map[string]any{"finding_id": env.FindingID, "dual": env.Dual.Status}, nil
}

func TestRegisterOperationExecutesRealEnginePath(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}

	sink := &fakeSink{}
	if err := RegisterOperation(e, sink); err != nil {
		t.Fatal(err)
	}

	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.Execute(context.Background(), "rgo.ingest@1.0.0", []float64{0}, map[string]string{
		"rgo_envelope_json":     string(raw),
		"authenticated_source":  "N02",
		"authenticated_target":  "N07",
		"authorized_capability": "rgo.ingest@1.0.0",
		"authorization_ref":     "AUTHZ-N02-RGO",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || !sink.called {
		t.Fatalf("RGO execution failed: %#v", result)
	}
}

func TestRegisterOperationSupportsLegacyFindingAlias(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	sink := &fakeSink{}
	if err := RegisterOperation(e, sink); err != nil {
		t.Fatal(err)
	}
	foundAlias := false
	for _, operation := range e.Operations() {
		if operation == "rgo.finding.ingest@1.0.0" {
			foundAlias = true
		}
	}
	if !foundAlias {
		t.Fatal("legacy RGO finding alias was not registered")
	}
	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	result, err := e.Execute(context.Background(), "rgo.finding.ingest", []float64{0}, map[string]string{
		"rgo_envelope_json":     string(raw),
		"authenticated_source":  "N02",
		"authenticated_target":  "N07",
		"authorized_capability": "rgo.finding.ingest",
		"authorization_ref":     "AUTHZ-N02-RGO",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || !sink.called {
		t.Fatalf("legacy RGO finding alias did not reach SARA sink: %#v", result)
	}
}

func TestRegisterOperationRejectsUnverifiedAuthority(t *testing.T) {
	e := newTestEngine(t)
	if err := RegisterOperation(e, &fakeSink{}); err != nil {
		t.Fatal(err)
	}
	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Execute(context.Background(), "rgo.ingest@1.0.0", []float64{0}, map[string]string{
		"rgo_envelope_json": string(raw),
	})
	if err == nil || err.Error() != "RGO_PEER_AUTHORITY_NOT_VERIFIED" {
		t.Fatalf("expected authority boundary rejection, got %v", err)
	}
}

func TestRegisterOperationRejectsMissingEnvelope(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterOperation(e, &fakeSink{}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N02", "N07", "command", "rgo.ingest@1.0.0", []float64{0})
	message.Metadata = map[string]string{
		"authenticated_source":  "N02",
		"authenticated_target":  "N07",
		"authorized_capability": "rgo.ingest@1.0.0",
		"authorization_ref":     "AUTHZ-N02-RGO",
	}
	_, err = e.Submit(context.Background(), message)
	if err == nil || err.Error() != "metadata.rgo_envelope_json is required" {
		t.Fatalf("expected missing envelope error, got %v", err)
	}
}
