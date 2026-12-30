package mesh

import (
	"context"
	"github.com/divibisoul/Orquestrador-/cooperation"
	"os"
	"testing"
	"time"
)

// This wrapper requests a real, signed owner description, then invokes the
// unchanged Coordinator contract. It isolates its authorization decision from
// discovery fallback behavior and can run on the exact RED base too.
type ownerDescriptionPeer struct {
	p        *PeerClient
	dispatch int
}

func (o *ownerDescriptionPeer) Discover(ctx context.Context, n string) (map[string]any, error) {
	return o.p.CallWithCorrelation(ctx, n, "mesh.describe", map[string]any{"from": "N07"}, "mycelium-real-describe")
}
func (o *ownerDescriptionPeer) CallWithCorrelation(ctx context.Context, n, cap string, payload map[string]any, corr string) (map[string]any, error) {
	o.dispatch++
	return o.p.CallWithCorrelation(ctx, n, cap, payload, corr)
}
func TestMyceliumRealN06DisabledRankRefusesDispatch(t *testing.T) {
	if os.Getenv("SOUL_MYCELIUM_LIVE_DISABLED") != "true" || os.Getenv("SOUL_MESH_N06_URL") == "" {
		t.Skip("requires real N06 local disabled fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	p, err := NewPeerClient(nil)
	if err != nil {
		t.Fatal(err)
	}
	transport := &ownerDescriptionPeer{p: p}
	c, _ := cooperation.New(transport)
	const rank = "support.context.rank@1.0.0"
	got, err := c.Handshake(ctx, "N06", rank, "mycelium-disabled")
	t.Logf("real signed N06 disabled descriptor handshake status=%s executable=%v error=%v", got.Status, got.Capabilities, err)
	if err == nil || got.Status != "capability_unavailable" {
		t.Fatal("disabled declared rank authorized")
	}
	if _, err = c.Exchange(ctx, "N06", rank, map[string]any{"query": "rede", "candidates": []any{map[string]any{"id": "x", "content": "rede"}}}, "mycelium-disabled-no-dispatch"); err == nil || transport.dispatch != 0 {
		t.Fatal("disabled rank dispatched")
	}
}
func TestMyceliumRealN06EnabledRankAndRefresh(t *testing.T) {
	if os.Getenv("SOUL_MYCELIUM_LIVE_ENABLED") != "true" || os.Getenv("SOUL_MESH_N06_URL") == "" {
		t.Skip("requires real N06 local enabled fixture")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	p, err := NewPeerClient(nil)
	if err != nil || p.mycelium == nil {
		t.Fatalf("missing native configuration: %v", err)
	}
	p.discoveryCacheTTL = 4 * time.Second
	first, err := p.Discover(ctx, "N06")
	if err != nil || !supportsExecutableCapability(first, "support.context.rank@1.0.0") {
		t.Fatalf("actual explicit rank unavailable: %v %v", first, err)
	}
	second, err := p.Discover(ctx, "N06")
	if err != nil || first["correlationId"] != second["correlationId"] {
		t.Fatal("fresh cache not reused")
	}
	time.Sleep(2200 * time.Millisecond)
	third, err := p.Discover(ctx, "N06")
	if err != nil || third["correlationId"] == first["correlationId"] {
		t.Fatal("stale cache not refreshed")
	}
	c, _ := cooperation.New(p)
	rank, err := c.Exchange(ctx, "N06", "support.context.rank@1.0.0", map[string]any{"query": "rede", "candidates": []any{map[string]any{"id": "one", "content": "rede neural"}}}, "mycelium-enabled-rank")
	if err != nil || rank["payload"].(map[string]any)["status"] != "VERIFIED" {
		t.Fatalf("actual rank failed: %v %v", rank, err)
	}
	t.Logf("real signed N06 fresh=%v refreshed=%v rank correlation=%v verified", first["correlationId"], third["correlationId"], rank["correlationId"])
}
