package mesh

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

func TestMyceliumGenerationGuardCannotDeleteNewerRefresh(t *testing.T) {
	p, _ := NewPeerClient(nil)
	p.discoveryCacheTTL = time.Minute
	p.storeDiscovery("N06", map[string]any{"executableCapabilities": []any{"old"}})
	p.discoveryMu.RLock()
	old := p.discoveryCache["N06"]
	p.discoveryMu.RUnlock()
	p.storeDiscovery("N06", map[string]any{"executableCapabilities": []any{"new"}})
	if _, ok := p.completeDiscoveryRead("N06", old, false); ok {
		t.Fatal("old invalid observation returned")
	}
	got, ok := p.discoveryFromCache("N06")
	if !ok || !supportsExecutableCapability(got, "new") {
		t.Fatal("older observation deleted newer refresh")
	}
}
func TestMyceliumConcurrentCacheReadersCannotMutateStoredAuthority(t *testing.T) {
	p, _ := NewPeerClient(nil)
	p.discoveryCacheTTL = time.Minute
	p.storeDiscovery("N06", map[string]any{"payload": map[string]any{"executableCapabilities": []any{"real"}}})
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 100; j++ {
				got, ok := p.discoveryFromCache("N06")
				if !ok {
					continue
				}
				got["payload"].(map[string]any)["executableCapabilities"].([]any)[0] = "forged"
			}
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := 0; i < 100; i++ {
			p.storeDiscovery("N06", map[string]any{"payload": map[string]any{"executableCapabilities": []any{"real"}}})
		}
	}()
	wg.Wait()
	got, ok := p.discoveryFromCache("N06")
	if !ok || !supportsExecutableCapability(got, "real") || supportsExecutableCapability(got, "forged") {
		t.Fatal("concurrent reader manufactured capability")
	}
}
func TestMyceliumNativeWindowProofBoundaries(t *testing.T) {
	for env, out := range map[string]string{"SOUL_MYCELIUM_TEST_PYTHON": "N07_MYCELIUM_PYTHON", "SOUL_MYCELIUM_TEST_BRIDGE": "N07_MYCELIUM_BRIDGE", "SOUL_MYCELIUM_TEST_SOURCE": "N07_MYCELIUM_SOURCE"} {
		v := os.Getenv(env)
		if v == "" {
			t.Skip("exact native Mycelium required")
		}
		t.Setenv(out, v)
	}
	t.Setenv("N07_MYCELIUM_BRIDGE_SHA256", MyceliumBridgeSHA)
	p, err := NewPeerClient(nil)
	if err != nil || p.mycelium == nil {
		t.Fatalf("missing configured witness: %v", err)
	}
	start := time.Now().Truncate(time.Microsecond)
	end := start.Add(4 * time.Second)
	for i, want := range []string{"fresh", "stale", "expired"} {
		proof, err := p.mycelium.proof(context.Background(), start, end, start.Add(time.Duration(i)*2*time.Second))
		if err != nil || proof.Freshness != want || proof.Pin != myceliumPin {
			t.Fatalf("native boundary: %+v %v", proof, err)
		}
	}
	// Invalid optional witness cannot certify cached authorization or fail startup.
	t.Setenv("N07_MYCELIUM_BRIDGE_SHA256", fmt.Sprintf("%064d", 0))
	bad, err := NewPeerClient(nil)
	if err != nil || bad.mycelium == nil {
		t.Fatalf("optional witness broke startup: %v", err)
	}
	bad.storeDiscovery("N06", map[string]any{"executableCapabilities": []any{"real"}})
	if _, ok := bad.discoveryFromCache("N06"); ok {
		t.Fatal("unconfirmed witness reused authorization")
	}
}
