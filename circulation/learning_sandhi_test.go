package circulation

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"github.com/divibisoul/Orquestrador-/learning"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
)

func TestNativeLearningSandhiOwnerWireAndNoRepeat(t *testing.T) {
	key := "fixture-only-32-character-owner-key"
	var mu sync.Mutex
	count := 0
	var captured map[string]any
	p, e := NewLearningSandhiPublisher(func(ctx context.Context, target, cap string, req map[string]any, corr string) (map[string]any, error) {
		mu.Lock()
		defer mu.Unlock()
		count++
		if target != "N01" || cap != "sara.origin.circulation@1.0.0" || req["capability"] != Event {
			return nil, errors.New("route")
		}
		packet, ok := req["packet"].(map[string]any)
		if !ok || packet["origin"] != "N07" || packet["target"] != "CCRO" {
			return nil, errors.New("packet")
		}
		b64, ok := packet["body_b64"].(string)
		if !ok || packet["originProof"] != originProof(key, "N07", "CCRO", "", Event, corr, b64) {
			return nil, errors.New("signature")
		}
		raw, e := base64.StdEncoding.Strict().DecodeString(b64)
		if e != nil {
			return nil, e
		}
		if json.Unmarshal(raw, &captured) != nil {
			return nil, errors.New("body")
		}
		receipt := map[string]any{"origin": "N07", "target": "CCRO", "correlationId": corr, "eventId": captured["eventId"], "state": "CONSUMED", "bodySha256": localHash(raw), "ccro_validation": true}
		payload, _ := json.Marshal(receipt)
		b := base64.StdEncoding.EncodeToString(payload)
		return map[string]any{"payload": map[string]any{"receipt_b64": b, "consumerProof": originProof(key, "N07", "CCRO", "/receipt", Event, corr, b)}}, nil
	}, key)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	m, _ := learning.New(n, c, nil)
	m.SetSandhiObserver(p.Observe)
	exp := learning.Experience{ID: "learn", CorrelationID: "corr-1", Source: "N02", Target: "N07", Capability: "neural.learn@1.0.0", Input: make([]float64, 8), TargetVector: make([]float64, 8), Confidence: 1}
	if e = m.Learn(context.Background(), exp); e != nil {
		t.Fatal(e)
	}
	p.Wait()
	if e = m.Learn(context.Background(), exp); !errors.Is(e, learning.ErrLearningAlreadyApplied) {
		t.Fatal(e)
	}
	exp.TargetVector[0] = 1
	if e = m.Learn(context.Background(), exp); !errors.Is(e, learning.ErrLearningIdentityConflict) {
		t.Fatal(e)
	}
	exp.ID = "invalid"
	exp.Confidence = 2
	if e = m.Learn(context.Background(), exp); e == nil {
		t.Fatal("invalid accepted")
	}
	p.Wait()
	mu.Lock()
	defer mu.Unlock()
	if count != 1 || m.Snapshot().Supervised != 1 || n.Parameters()["learning_steps"] != uint64(1) {
		t.Fatal(count, m.Snapshot(), n.Parameters())
	}
	data := captured["data"].(map[string]any)
	if data["kind"] != "ccro.sandhi.observation@1.0.0" || data["operation"] != "neural.learn@1.0.0" || data["operation_correlation_id"] != "corr-1" || data["prior_fruit_id"] != nil {
		t.Fatal(data)
	}
	phases := data["phases"].([]any)
	if len(phases) != 3 {
		t.Fatal(phases)
	}
	expected := []string{"INPUT_RECEIVED", "VALIDATED_AND_ROUTED", "EFFECT_APPLIED"}
	for i, p := range phases {
		ev := p.(map[string]any)["evidence"].(map[string]any)
		if ev["state"] != expected[i] || !learningHex.MatchString(ev["artifact_sha256"].(string)) {
			t.Fatal(ev)
		}
	}
	if s := p.Statuses(); len(s) != 1 || s[0].State != "TRANSPORT_ONLY" {
		t.Fatal(s)
	}
}
func TestLearningSandhiBadReceiptDoesNotAffectLearning(t *testing.T) {
	p, e := NewLearningSandhiPublisher(func(context.Context, string, string, map[string]any, string) (map[string]any, error) {
		return map[string]any{"payload": map[string]any{"receipt_b64": "invalid", "consumerProof": "invalid"}}, nil
	}, "fixture-only-32-character-owner-key")
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	m, _ := learning.New(n, c, nil)
	m.SetSandhiObserver(p.Observe)
	exp := learning.Experience{ID: "feedback", CorrelationID: "corr-2", Source: "N02", Target: "N07", Capability: "neural.forward", Reward: 1, Confidence: 1}
	if e = m.Feedback(context.Background(), exp); e != nil {
		t.Fatal(e)
	}
	p.Wait()
	if s := p.Statuses(); len(s) != 1 || s[0].State != "UNCONFIRMED" || m.Snapshot().Feedback != 1 {
		t.Fatal(s, m.Snapshot())
	}
}
