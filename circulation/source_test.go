package circulation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestNativeSourceAndDistinctControl(t *testing.T) {
	var mu sync.Mutex
	var kinds []string
	s := NewSource(func(ctx context.Context, cap string, p map[string]any) (map[string]any, error) {
		mu.Lock()
		defer mu.Unlock()
		if p["origin"] != "N07" {
			t.Error("origin")
		}
		kinds = append(kinds, cap)
		return map[string]any{"state": "FIXTURE_ONLY"}, nil
	})
	defer s.Close()
	e, err := s.Publish(context.Background(), "N01", map[string]any{"value": 1})
	if err != nil || e["sourceSubscriberInvocations"] != 1 || e["state"] != "FIXTURE_ONLY" {
		t.Fatal(e, err)
	}
	c, err := s.Regulate(context.Background(), "N02", .5, .85)
	if err != nil || c["state"] != "FIXTURE_ONLY" {
		t.Fatal(c, err)
	}
	if len(kinds) != 2 || kinds[0] != Event || kinds[1] != Control {
		t.Fatal(kinds)
	}
	if _, err = s.Regulate(context.Background(), "N07", .5, .85); err == nil {
		t.Fatal("self route accepted")
	}
}
func TestV3WireSource(t *testing.T) {
	key := "local-N07-N01-key-xxxxxxxxxxxxxxxxxxxxxxxx"
	corr := "corr"
	p := map[string]any{"origin": "N07", "target": "N01", "eventId": "evt", "correlationId": corr, "type": "soul.observation", "data": map[string]any{"value": 1}}
	wire, err := SignOrigin("N07", "N01", Event, corr, p, key)
	if err != nil {
		t.Fatal(err)
	}
	mac := func(part, b string) string {
		h := hmac.New(sha256.New, []byte(key))
		h.Write([]byte("soul.circulation/3" + part + "\nN07\nN01\n" + Event + "\n" + corr + "\n" + b))
		return hex.EncodeToString(h.Sum(nil))
	}
	if wire["originProof"] != mac("", wire["body_b64"].(string)) {
		t.Fatal("wire proof")
	}
	receipt := map[string]any{"origin": "N07", "consumer": "N01", "eventId": "evt", "correlationId": corr, "state": "CONSUMED"}
	raw, _ := json.Marshal(receipt)
	enc := base64.StdEncoding.EncodeToString(raw)
	outer := map[string]any{"receipt_b64": enc, "consumerProof": mac("/receipt", enc)}
	if r, e := VerifyOwnerReceipt("N07", "N01", Event, corr, outer, key); e != nil || r["state"] != "CONSUMED" {
		t.Fatal(r, e)
	}
	if _, e := VerifyOwnerReceipt("N07", "N02", Event, corr, outer, key); e == nil {
		t.Fatal("wrong target accepted")
	}
}
func TestSourceControlCapacity(t *testing.T) {
	var active, max atomic.Int32
	release := make(chan struct{})
	s := NewSource(func(ctx context.Context, cap string, p map[string]any) (map[string]any, error) {
		n := active.Add(1)
		for {
			old := max.Load()
			if n <= old || max.CompareAndSwap(old, n) {
				break
			}
		}
		defer active.Add(-1)
		select {
		case <-release:
			return map[string]any{"state": "FIXTURE_ONLY"}, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	})
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := 0; i < 35; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = s.Regulate(ctx, "N01", .5, .85) }()
	}
	until := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(until) {
		s.mu.Lock()
		queued := len(s.controls)
		s.mu.Unlock()
		if active.Load() == 3 && queued == 32 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	s.mu.Lock()
	queued := len(s.controls)
	s.mu.Unlock()
	if active.Load() != 3 || queued != 32 {
		close(release)
		wg.Wait()
		t.Fatalf("active %d queued %d", active.Load(), queued)
	}
	if _, e := s.Regulate(ctx, "N01", .5, .85); e == nil || e.Error() != "CIRCULATION_CAPACITY" {
		close(release)
		wg.Wait()
		t.Fatal(e)
	}
	close(release)
	wg.Wait()
	if max.Load() != 3 {
		t.Fatal(max.Load())
	}
}
