package mesh

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/circulation"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestJEVLogicalIngressOwnerProofReplayAndLimits(t *testing.T) {
	key := "test-jev-gateway-exclusive-xxxxxxxxxxxx"
	pair := "test-jev-n07-owner-exclusive-yyyyyyyyy"
	now := time.Unix(1798650000, 0)
	receiver := circulation.NewOriginReceiver(pair, "JEV", func() time.Time { return now })
	defer receiver.Close()
	calls := 0
	g := newJEVLogicalGateway(key, func() time.Time { return now }, func(ctx context.Context, r jevLogicalRequest) (map[string]any, error) {
		calls++
		if r.Capability == "mesh.ping" {
			return map[string]any{"ok": true, "nucleus": "N07"}, nil
		}
		return receiver.Receive(ctx, r.Capability, r.CorrelationID, r.Payload)
	})
	req := func(origin, target, cap, id string, p map[string]any, bad bool, offset int64) *httptest.ResponseRecorder {
		raw, _ := json.Marshal(map[string]any{"origin": origin, "target": target, "capability": cap, "correlation_id": "corr-" + id, "issued_at_ms": now.UnixMilli() + offset, "id": id, "payload": p})
		r := httptest.NewRequest("POST", "/mesh/origin/circulation", strings.NewReader(string(raw)))
		r.RemoteAddr = "127.0.0.1:10001"
		r.Header.Set("X-Logical-Origin-Hmac", logicalMAC(key, raw))
		if bad {
			r.Header.Set("X-Logical-Origin-Hmac", strings.Repeat("0", 64))
		}
		w := httptest.NewRecorder()
		g.ServeHTTP(w, r)
		if !bad && origin == "JEV" && w.Code != 413 {
			if w.Header().Get("X-Logical-Receipt-Hmac") != logicalMAC(key, append([]byte("soul.logical.gateway/1/receipt\n"), w.Body.Bytes()...)) {
				t.Fatal("receipt not bound")
			}
			var body map[string]any
			json.Unmarshal(w.Body.Bytes(), &body)
			if body["requestSha256"] != logicalHash(raw) || body["correlationId"] != "corr-"+id || body["gateway"] != "N07" {
				t.Fatal("receipt identity", body)
			}
		}
		return w
	}
	if req("JEV", "N07", "mesh.ping", "bad", map[string]any{}, true, 0).Code != 403 || calls != 0 {
		t.Fatal("unsigned dispatch")
	}
	if req("JEV", "JEV", "mesh.ping", "self", map[string]any{}, false, 0).Code != 422 || calls != 0 {
		t.Fatal("self")
	}
	if req("JEV", "N07", "arbitrary", "cap", map[string]any{}, false, 0).Code != 422 || calls != 0 {
		t.Fatal("capability")
	}
	if req("JEV", "N07", "mesh.ping", "stale", map[string]any{}, false, -31000).Code != 422 || calls != 0 {
		t.Fatal("stale")
	}
	if req("JEV", "N07", "mesh.ping", "ping", map[string]any{}, false, 0).Code != 200 || calls != 1 {
		t.Fatal("ping")
	}
	if req("JEV", "N07", "mesh.ping", "ping", map[string]any{}, false, 0).Code != 409 || calls != 1 {
		t.Fatal("replay")
	}
	packet, err := circulation.SignOrigin("JEV", "N07", circulation.Event, "corr-obs", map[string]any{"origin": "JEV", "target": "N07", "eventId": "obs", "correlationId": "corr-obs", "type": "soul.observation", "data": map[string]any{"value": 1}}, pair)
	if err != nil {
		t.Fatal(err)
	}
	w := req("JEV", "N07", circulation.Event, "obs", packet, false, 0)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	var receipt map[string]any
	json.Unmarshal(w.Body.Bytes(), &receipt)
	val, err := circulation.VerifyOwnerReceipt("JEV", "N07", circulation.Event, "corr-obs", receipt["payload"].(map[string]any), pair)
	if err != nil || val["state"] != "CONSUMED" {
		t.Fatal(val, err)
	}
}
