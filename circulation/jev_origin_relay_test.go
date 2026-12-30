package circulation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestLocalN07OriginOwnerRelay(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		var p map[string]any
		if json.NewDecoder(r.Body).Decode(&p) != nil {
			t.Error("invalid body")
		}
		if p["source"] != "N07" || p["gateway"] != "N07" || p["capability"] != Event || p["correlation_id"] != "corr" {
			t.Error(p)
		}
		data, _ := p["payload"].(map[string]any)
		if data["origin"] != "N07" || data["target"] != "JEV" || data["originProof"] != strings.Repeat("a", 64) {
			t.Error(data)
		}
		json.NewEncoder(w).Encode(map[string]any{"receipt_b64": "e30=", "consumerProof": strings.Repeat("b", 64)})
	}))
	defer server.Close()
	packet := map[string]any{"origin": "N07", "target": "JEV", "body_b64": "e30=", "originProof": strings.Repeat("a", 64)}
	r, status, e := ForwardJEVOrigin(context.Background(), server.URL, "N07", Event, "corr", time.Now().UnixMilli(), packet)
	if e != nil || status != 200 || r["consumerProof"] != strings.Repeat("b", 64) {
		t.Fatal(r, status, e)
	}
	if _, status, e = ForwardJEVOrigin(context.Background(), server.URL, "N06", Event, "corr", time.Now().UnixMilli(), packet); e == nil || status != 422 {
		t.Fatal(status, e)
	}
	if NativeOrigin("N07") {
		t.Fatal("physical remote self accepted")
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
