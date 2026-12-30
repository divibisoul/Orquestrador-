package circulation

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestOwnerObservationAndVagusEffects(t *testing.T) {
	key := "local-n07-key-distinct-xxxxxxxxxxxxxxxx"
	now := time.Now()
	r := NewReceiver(key, func() time.Time { return now })
	defer r.Close()
	seq := 0
	send := func(cap string, factor float64) (map[string]any, error) {
		seq++
		c := fmt.Sprintf("corr-%d", seq)
		var p map[string]any
		if cap == Event {
			p = map[string]any{"origin": "N01", "target": "N07", "eventId": fmt.Sprintf("e%d", seq), "correlationId": c, "type": "soul.observation", "data": map[string]any{"value": seq}}
		} else {
			p = map[string]any{"origin": "N01", "target": "N07", "commandId": fmt.Sprintf("cmd%d", seq), "causationId": c, "command": "calm", "processingRateFactor": factor, "priority": .85}
		}
		b, _ := json.Marshal(p)
		s := base64.StdEncoding.EncodeToString(b)
		out, err := r.Receive(context.Background(), cap, c, map[string]any{"origin": "N01", "target": "N07", "body_b64": s, "originProof": proof(key, "", cap, c, s)})
		if err != nil {
			return nil, err
		}
		enc := out["receipt_b64"].(string)
		if out["consumerProof"] != proof(key, "/receipt", cap, c, enc) {
			t.Fatal("receipt auth")
		}
		raw, _ := base64.StdEncoding.DecodeString(enc)
		var val map[string]any
		json.Unmarshal(raw, &val)
		return val, nil
	}
	if p, e := send(Event, 0); e != nil || p["state"] != "CONSUMED" {
		t.Fatalf("event %v %v", p, e)
	}
	if p, e := send(Control, .5); e != nil || p["state"] != "APPLIED" || p["after"] != float64(4) {
		t.Fatalf("control %v %v", p, e)
	}
	for i := 0; i < 4; i++ {
		if _, e := send(Event, 0); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := send(Event, 0); e == nil || e.Error() != "CIRCULATION_RATE_LIMIT" {
		t.Fatalf("gate %v", e)
	}
	if p, e := send(Control, .5); e != nil || p["state"] != "NO_EFFECT" {
		t.Fatalf("repeat %v %v", p, e)
	}
	if _, e := send(Event, 0); e == nil || e.Error() != "CIRCULATION_RATE_LIMIT" {
		t.Fatalf("gate refreshed %v", e)
	}
	now = now.Add(11 * time.Second)
	for i := 0; i < 8; i++ {
		if _, e := send(Event, 0); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := send(Event, 0); e == nil || e.Error() != "CIRCULATION_RATE_LIMIT" {
		t.Fatalf("expired gate %v", e)
	}
}
