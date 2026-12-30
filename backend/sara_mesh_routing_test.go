package backend

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func goodMeshReceipt(cap, corr string) map[string]any {
	return map[string]any{"payload": map[string]any{"contract": "soul.sara.mesh-relay/1", "owner": "SARA", "provider": "SARA", "gateway": "N01", "capability": cap, "correlationId": corr, "upstreamCorrelationVerified": true, "payload": map[string]any{"ok": true}}}
}
func TestSARAMeshActiveNeverCallsDirectOrFallsBackOnUnknownEffect(t *testing.T) {
	directCalls, meshCalls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { directCalls++; w.Write([]byte(`{"ok":true}`)) }))
	defer server.Close()
	p := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "legacy"})
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	err := p.ConfigureMeshFromEnv(func(_ context.Context, target, cap string, _ map[string]any, corr string) (map[string]any, error) {
		meshCalls++
		if target != "N01" {
			t.Fatal(target)
		}
		if cap == "sara.cycle@1.0.0" {
			return nil, errors.New("timeout")
		}
		return goodMeshReceipt(cap, corr), nil
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = p.Capabilities(context.Background(), "valid"); err != nil {
		t.Fatal(err)
	}
	if _, err = p.Cycle(context.Background(), "local", "cycle", "m"); err == nil {
		t.Fatal("unknown effect accepted")
	}
	if _, err = p.ContinuityStatus(context.Background(), "gap"); err == nil {
		t.Fatal("unsupported route accepted")
	}
	if directCalls != 0 || meshCalls != 2 {
		t.Fatalf("direct=%d mesh=%d", directCalls, meshCalls)
	}
}
func TestSARAMeshShadowOnlyReadsAndCanarySelectsExactCapability(t *testing.T) {
	directCalls, meshCalls := 0, 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { directCalls++; w.Write([]byte(`{"ok":true}`)) }))
	defer server.Close()
	p := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "legacy"})
	call := func(_ context.Context, _, cap string, _ map[string]any, corr string) (map[string]any, error) {
		meshCalls++
		return goodMeshReceipt(cap, corr), nil
	}
	t.Setenv("SOUL_SARA_MESH_MODE", "shadow")
	_ = p.ConfigureMeshFromEnv(call, true)
	if _, err := p.Capabilities(context.Background(), "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Cycle(context.Background(), "local", "cycle", "m"); err != nil {
		t.Fatal(err)
	}
	if directCalls != 2 || meshCalls != 1 {
		t.Fatalf("shadow direct=%d mesh=%d", directCalls, meshCalls)
	}
	t.Setenv("SOUL_SARA_MESH_MODE", "canary")
	t.Setenv("SOUL_SARA_MESH_CANARY", "sara.capabilities@1.0.0")
	_ = p.ConfigureMeshFromEnv(call, true)
	if _, err := p.Capabilities(context.Background(), "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.State(context.Background(), "s"); err != nil {
		t.Fatal(err)
	}
	if directCalls != 3 || meshCalls != 2 {
		t.Fatalf("canary direct=%d mesh=%d", directCalls, meshCalls)
	}
}
