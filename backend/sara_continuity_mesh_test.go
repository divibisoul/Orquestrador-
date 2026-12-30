package backend

import (
	"context"
	"testing"
)

func TestContinuityMeshScopeAndCallerBeforeDispatch(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	t.Setenv("SOUL_CONTINUITY_MESH_KEY", "continuity-local-test-key-32-bytes!")
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "test-user")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	p := NewSARAProxy(Config{})
	calls := 0
	if err := p.ConfigureMeshFromEnv(func(_ context.Context, _, cap string, data map[string]any, corr string) (map[string]any, error) {
		calls++
		if data["encoded"] == nil || data["mac"] == nil || data["nonce"] == nil {
			t.Fatal("unsigned scope")
		}
		// A fake shared-Mesh receipt cannot demonstrate the separate key.
		return goodMeshReceipt(cap, corr), nil
	}, true); err != nil {
		t.Fatal(err)
	}
	rec := map[string]any{"scope_user": "test-user", "scope_agent": "SOUL.N07", "record_id": "fixture"}
	if _, err := p.ContinuityRecord(context.Background(), rec, true, "a"); err == nil {
		t.Fatal("untrusted caller accepted")
	}
	ctx := WithContinuityAppAuthorization(context.Background())
	if _, err := p.ContinuityRecover(ctx, "other", "SOUL.N07", false, "", 20, "b"); err == nil {
		t.Fatal("wrong scope accepted")
	}
	if _, err := p.ContinuityRecord(ctx, rec, false, "c"); err == nil {
		t.Fatal("non-durable accepted")
	}
	if calls != 0 {
		t.Fatal("dispatch before auth")
	}
	if _, err := p.ContinuityRecord(ctx, rec, true, "d"); err == nil {
		t.Fatal("unsigned response accepted")
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
