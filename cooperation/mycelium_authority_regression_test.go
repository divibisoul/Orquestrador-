package cooperation

import (
	"context"
	"testing"
)

func TestMyceliumDeclaredDisabledRankNeverDispatched(t *testing.T) {
	const cap = "support.context.rank@1.0.0"
	peers := &fakePeers{discovery: map[string]map[string]any{"N06": {"payload": map[string]any{"executableCapabilities": []any{"support.context"}, "capabilities": []any{"support.context", cap}, "agents": []any{map[string]any{"capabilities": []any{cap}}}}}}}
	c, _ := New(peers)
	got, err := c.Handshake(context.Background(), "N06", cap, "disabled-rank")
	if err == nil || got.Status != "capability_unavailable" {
		t.Fatalf("declared-only admitted: %+v %v", got, err)
	}
	if _, err = c.Exchange(context.Background(), "N06", cap, nil, "disabled-rank-dispatch"); err == nil || peers.calls != 0 {
		t.Fatal("declared-only dispatched")
	}
	if _, err = c.Exchange(context.Background(), "N06", "support.context", nil, "allowed-context"); err != nil || peers.calls != 1 {
		t.Fatalf("explicit executable denied: %v", err)
	}
}

func TestMyceliumLegacyN01AllowlistOnlyDirectAndNoExplicitNegativeOverride(t *testing.T) {
	peers := &fakePeers{discovery: map[string]map[string]any{"N01": {"payload": map[string]any{"capabilities": []any{"mesh.discovery", "cooperation.exchange@1.0.0"}, "agents": []any{map[string]any{"capabilities": []any{"mesh.health"}}}}}}}
	c, _ := New(peers)
	for _, denied := range []string{"cooperation.exchange@1.0.0", "mesh.health"} {
		if _, err := c.Handshake(context.Background(), "N01", denied, "denied"); err == nil {
			t.Fatalf("legacy authority expanded to %s", denied)
		}
	}
	if _, err := c.Handshake(context.Background(), "N01", "mesh.discovery", "allowed"); err != nil {
		t.Fatal(err)
	}
	peers.discovery["N01"]["payload"].(map[string]any)["executableCapabilities"] = []any{}
	if _, err := c.Handshake(context.Background(), "N01", "mesh.discovery", "explicit-empty"); err == nil {
		t.Fatal("explicit empty list overridden")
	}
}
