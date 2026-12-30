package mesh

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPeerClientSendsExplicitAuthenticatedHTTPTransport(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	var captured canonicalWireEnvelope
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&captured); err != nil {
			t.Error(err)
			return
		}
		// Like the actual N06 validator: present null is not an allowed
		// transport, and the HMAC must bind the explicit wire value.
		if captured.Transport != "HTTP" || captured.Meta["transport"] != "HTTP" {
			t.Errorf("outbound transport is not explicit and consistent: %v", captured.Transport)
		}
		canonical, err := canonicalN01Bytes(captured, captured.Nonce)
		if err != nil {
			t.Error(err)
			return
		}
		mac := hmac.New(sha256.New, []byte(secret))
		_, _ = mac.Write(canonical)
		if r.Header.Get("X-Soul-Mesh-HMAC") != hex.EncodeToString(mac.Sum(nil)) {
			t.Error("authenticated transport mismatch")
		}
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"fixture only; no remote effect"}`))
	}))
	defer s.Close()
	t.Setenv("SOUL_MESH_HMAC_SECRET", secret)
	t.Setenv("SOUL_MESH_N06_URL", s.URL)
	client, err := NewPeerClient(s.Client())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, _ = client.CallWithCorrelation(ctx, "N06", "mesh.ping", map[string]any{}, "test-transport")
	if captured.Source != "N07" || captured.Target != "N06" {
		t.Fatalf("native client was not observed: %+v", captured)
	}
}
