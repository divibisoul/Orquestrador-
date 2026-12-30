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

func TestCCROFourOperationsUseVersionedMeshWithoutDirectFallback(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	e := newSARARegistrationEngine(t)
	defer e.Shutdown(context.Background())
	p := NewSARAProxy(Config{})
	seen := map[string]int{}
	if err := p.ConfigureMeshFromEnv(func(_ context.Context, target, cap string, payload map[string]any, corr string) (map[string]any, error) {
		if target != "N01" || corr == "" {
			t.Fatalf("relation lost: %s %s", target, corr)
		}
		seen[cap]++
		if cap == "sara.ccro.transition@1.0.0" && payload["current_state"] != "IDENTIFIED" {
			t.Fatalf("payload lost: %#v", payload)
		}
		if cap == "sara.ccro.reopen@1.0.0" && payload["reason"] != "new evidence" {
			t.Fatalf("payload lost: %#v", payload)
		}
		return goodMeshReceipt(cap, corr), nil
	}, true); err != nil {
		t.Fatal(err)
	}
	if err := RegisterSARAOperations(e, p); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ op, body string }{
		{"sara.ccro.describe@1.0.0", ""}, {"sara.ccro.validate@1.0.0", ""},
		{"sara.ccro.transition@1.0.0", `{"current_state":"IDENTIFIED","next_state":"INVESTIGATED","evidence":{"identity":"fixture"}}`},
		{"sara.ccro.reopen@1.0.0", `{"current_state":"VALIDATED","target_state":"INVESTIGATED","reason":"new evidence","provenance_refs":["fixture"]}`},
	} {
		if !contains(e.Operations(), tc.op) {
			t.Fatalf("operation not registered: %s", tc.op)
		}
		r, err := e.Execute(context.Background(), tc.op, nil, map[string]string{"sara_ccro_json": tc.body})
		if err != nil || r.Metadata["sara_transport"] != "SOUL_MESH_VIA_N01" || seen[tc.op] != 1 {
			t.Fatalf("operation=%s result=%+v err=%v count=%d", tc.op, r, err, seen[tc.op])
		}
	}
	if _, err := e.Execute(context.Background(), "sara.ccro.transition@1.0.0", nil, map[string]string{"sara_ccro_json": "[]"}); err == nil {
		t.Fatal("invalid body accepted")
	}
	if seen["sara.ccro.transition@1.0.0"] != 1 {
		t.Fatal("invalid body reached Mesh")
	}
	t.Setenv("SOUL_SARA_MESH_MODE", "direct")
	_ = p.ConfigureMeshFromEnv(nil, false)
	if _, err := e.Execute(context.Background(), "sara.ccro.describe@1.0.0", nil, nil); err == nil {
		t.Fatal("unselected governance accepted")
	}
}

func TestHistoricalPR184TypedAndMetadataInterfacesPreservedThroughMesh(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	p := NewSARAProxy(Config{})
	calls := 0
	if err := p.ConfigureMeshFromEnv(func(_ context.Context, target, cap string, payload map[string]any, corr string) (map[string]any, error) {
		calls++
		if target != "N01" || corr == "" {
			t.Fatal("mesh relation missing")
		}
		if cap == "sara.ccro.transition@1.0.0" && payload["current_state"] != "IDENTIFIED" {
			t.Fatal("historical state lost", payload)
		}
		if cap == "sara.ccro.reopen@1.0.0" && payload["reason"] != "new evidence" {
			t.Fatal("historical reason lost", payload)
		}
		return goodMeshReceipt(cap, corr), nil
	}, true); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := p.CCRODescribe(ctx, "describe"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.CCROValidate(ctx, "validate"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.CCROTransition(ctx, "IDENTIFIED", "INVESTIGATED", map[string]any{"identity": "fixture"}, "transition"); err != nil {
		t.Fatal(err)
	}
	if _, err := p.CCROReopen(ctx, "VALIDATED", "INVESTIGATED", "new evidence", []string{"fixture"}, "reopen"); err != nil {
		t.Fatal(err)
	}
	e := newSARARegistrationEngine(t)
	defer e.Shutdown(ctx)
	if err := RegisterSARAOperations(e, p); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute(ctx, "sara.ccro.transition@1.0.0", nil, map[string]string{"sara_ccro_current_state": "IDENTIFIED", "sara_ccro_next_state": "INVESTIGATED", "sara_ccro_evidence_json": `{"identity":"fixture"}`}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Execute(ctx, "sara.ccro.reopen@1.0.0", nil, map[string]string{"sara_ccro_current_state": "VALIDATED", "sara_ccro_target_state": "INVESTIGATED", "sara_ccro_reason": "new evidence", "sara_ccro_provenance_refs_json": `["fixture"]`}); err != nil {
		t.Fatal(err)
	}
	if calls != 6 {
		t.Fatal("expected six exact Mesh dispatches", calls)
	}
	t.Setenv("SOUL_SARA_MESH_MODE", "direct")
	_ = p.ConfigureMeshFromEnv(nil, false)
	if _, err := p.CCRODescribe(ctx, "direct"); err == nil {
		t.Fatal("direct legacy CCRO bypass enabled")
	}
}
