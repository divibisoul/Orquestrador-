package circulation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"
	"time"
)

func TestN02OriginV3(t *testing.T) {
	key := "test-n02-n07-pair-xxxxxxxxxxxxxxxxxxx"
	now := time.Now()
	r := NewOriginReceiver(key, "N02", func() time.Time { return now })
	defer r.Close()
	seq := 0
	mac := func(part, cap, corr, b64 string) string {
		m := hmac.New(sha256.New, []byte(key))
		m.Write([]byte("soul.circulation/3" + part + "\nN02\nN07\n" + cap + "\n" + corr + "\n" + b64))
		return hex.EncodeToString(m.Sum(nil))
	}
	send := func(cap string, bad bool) (map[string]any, error) {
		seq++
		corr := fmt.Sprintf("corr-%d", seq)
		p := map[string]any{"origin": "N02", "target": "N07"}
		if cap == Event {
			p["eventId"] = corr
			p["correlationId"] = corr
			p["type"] = "soul.observation"
			p["data"] = map[string]any{"value": seq}
		} else {
			p["commandId"] = corr
			p["causationId"] = corr
			p["command"] = "calm"
			p["processingRateFactor"] = .5
			p["priority"] = .85
		}
		raw, _ := json.Marshal(p)
		b := base64.StdEncoding.EncodeToString(raw)
		sig := mac("", cap, corr, b)
		if bad {
			sig = string(make([]byte, 64))
		}
		result, e := r.Receive(context.Background(), cap, corr, map[string]any{"origin": "N02", "target": "N07", "body_b64": b, "originProof": sig})
		if e != nil {
			return nil, e
		}
		enc := result["receipt_b64"].(string)
		if result["consumerProof"] != mac("/receipt", cap, corr, enc) {
			t.Fatal("invalid signature")
		}
		dec, _ := base64.StdEncoding.DecodeString(enc)
		var receipt map[string]any
		json.Unmarshal(dec, &receipt)
		d := sha256.Sum256(raw)
		if receipt["origin"] != "N02" || receipt["bodySha256"] != hex.EncodeToString(d[:]) {
			t.Fatal(receipt)
		}
		return receipt, nil
	}
	if _, e := send(Event, true); e == nil || e.Error() != "CIRCULATION_AUTH_REQUIRED" {
		t.Fatal(e)
	}
	if p, e := send(Event, false); e != nil || p["state"] != "CONSUMED" {
		t.Fatal(p, e)
	}
	if p, e := send(Control, false); e != nil || p["after"] != float64(4) {
		t.Fatal(p, e)
	}
	for i := 0; i < 4; i++ {
		if _, e := send(Event, false); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := send(Event, false); e == nil || e.Error() != "CIRCULATION_RATE_LIMIT" {
		t.Fatal(e)
	}
	if p, e := send(Control, false); e != nil || p["state"] != "NO_EFFECT" {
		t.Fatal(p, e)
	}
	if _, e := send(Event, false); e == nil || e.Error() != "CIRCULATION_RATE_LIMIT" {
		t.Fatal(e)
	}
}
