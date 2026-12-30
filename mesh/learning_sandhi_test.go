package mesh

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/learning"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthenticatedMeshCanonicalLearningSandhi(t *testing.T) {
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	g := supergpuCompat.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	m, err := learning.New(n, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := orchestrator.RegisterLearningOperations(e, m, n); err != nil {
		t.Fatal(err)
	}
	h := NewHTTPGateway(e)
	h.Secret = testSecret
	h.AllowUnauthenticatedLocal = false
	call := func(v []float64, wantStatus int) map[string]any {
		wire := canonicalRequest("request", "neural.learn@1.0.0", "mesh-training-sandhi-1", v)
		rawBytes, _ := json.Marshal(wire)
		var raw canonicalWireEnvelope
		if err := json.Unmarshal(rawBytes, &raw); err != nil {
			t.Fatal(err)
		}
		unsigned, err := canonicalN01Bytes(raw, raw.Nonce)
		if err != nil {
			t.Fatal(err)
		}
		mac := hmac.New(sha256.New, []byte(testSecret))
		mac.Write(unsigned)
		wire["hmac"] = hex.EncodeToString(mac.Sum(nil))
		body, _ := json.Marshal(wire)
		req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
		req.Header.Set("x-soul-mesh-nonce", raw.Nonce)
		req.Header.Set("x-soul-mesh-hmac", wire["hmac"].(string))
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var reply map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &reply); err != nil {
			t.Fatal(err)
		}
		if rec.Code != wantStatus {
			t.Fatal(rec.Code, reply)
		}
		if err := verifyResponseHMAC(reply, testSecret); err != nil {
			t.Fatal(err)
		}
		if reply["correlationId"] != "mesh-training-sandhi-1" {
			t.Fatal(reply)
		}
		return reply["payload"].(map[string]any)
	}
	input := make([]float64, 16)
	first := call(input, 200)
	if first["metadata"].(map[string]any)["learning_state"] != "APPLIED" {
		t.Fatal(first)
	}
	second := call(input, 200)
	if second["metadata"].(map[string]any)["learning_state"] != "NO_EFFECT" {
		t.Fatal(second)
	}
	input[0] = 1
	third := call(input, 400)
	if third["error"] != "LEARNING_IDENTITY_CONFLICT" {
		t.Fatal(third)
	}
	if m.Snapshot().Supervised != 1 || n.Parameters()["learning_steps"] != uint64(1) {
		t.Fatal(m.Snapshot(), n.Parameters())
	}
}
