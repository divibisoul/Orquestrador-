package orchestrator

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"os"
	"strings"
	"testing"
)

func newExternalTestEngine(t *testing.T) (*Engine, ExternalAdapterRegistry) {
	t.Helper()
	n, _ := neural.New(4, .05)
	c, _ := prefrontal.New(.1, 8)
	g := supergpu.New(nil)
	e, err := New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewExternalAdapterRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterExternalAdapterOperations(e, r); err != nil {
		t.Fatal(err)
	}
	return e, r
}
func TestExternalAdapterManifestHasSixteenProviders(t *testing.T) {
	_, r := newExternalTestEngine(t)
	if len(r.byID) != 16 {
		t.Fatalf("providers=%d", len(r.byID))
	}
}
func TestExternalAdapterExecutionFailsClosedByDefault(t *testing.T) {
	e, _ := newExternalTestEngine(t)
	old := os.Getenv("SOUL_EXTERNAL_EXECUTE_LANGGRAPH")
	t.Cleanup(func() { _ = os.Setenv("SOUL_EXTERNAL_EXECUTE_LANGGRAPH", old) })
	_ = os.Unsetenv("SOUL_EXTERNAL_EXECUTE_LANGGRAPH")
	_, err := e.Execute(context.Background(), "external.langgraph.execute@1.0.0", nil, map[string]string{"external_operation": "workflow.invoke", "input": "x"})
	if err == nil || !strings.Contains(err.Error(), "EXTERNAL_ADAPTER_DISABLED") {
		t.Fatalf("unexpected error: %v", err)
	}
}
func TestExternalAdapterProbeRegistered(t *testing.T) {
	e, _ := newExternalTestEngine(t)
	if _, err := e.Execute(context.Background(), "external.langgraph.probe@1.0.0", nil, nil); err != nil {
		t.Fatalf("probe failed: %v", err)
	}
}


func TestExternalAdapterOperationsRespectPrimaryOwner(t *testing.T) {
	e, registry := newExternalTestEngine(t)
	defer e.Shutdown(context.Background())

	for _, operation := range e.Operations() {
		if operation == "external.openhands.execute@1.0.0" || operation == "external.openhands.probe@1.0.0" {
			t.Fatalf("N07 must not register an adapter owned by N06: %s", operation)
		}
	}

	_, err := e.Execute(context.Background(), ExternalFederationExecuteOperation, nil, map[string]string{
		"provider": "openhands", "external_operation": "agent.execute",
	})
	if err == nil || !strings.Contains(err.Error(), "EXTERNAL_PROVIDER_OWNER_MISMATCH:N06") {
		t.Fatalf("non-owner execution must fail at the ownership boundary: %v", err)
	}

	result, err := e.Execute(context.Background(), ExternalFederationDescribeOperation, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	var inventory map[string]any
	if err := json.Unmarshal([]byte(result.Metadata["federation_json"]), &inventory); err != nil {
		t.Fatal(err)
	}
	providers, ok := inventory["providers"].([]any)
	if !ok || len(providers) != len(registry.byID) {
		t.Fatalf("discovery must preserve the complete provider inventory: %#v", inventory)
	}
	foundOpenHands := false
	for _, raw := range providers {
		provider, ok := raw.(map[string]any)
		if !ok || provider["id"] != "openhands" {
			continue
		}
		foundOpenHands = true
		if provider["owner"] != "N06" || provider["ownedHere"] != false || provider["executionEnabled"] != false {
			t.Fatalf("external inventory transferred N06 ownership to N07: %#v", provider)
		}
	}
	if !foundOpenHands {
		t.Fatal("the external field inventory must not hide providers owned by other nuclei")
	}
}
