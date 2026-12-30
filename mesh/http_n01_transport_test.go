package mesh

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func signedTypeScriptMetaNonceRequest(t *testing.T, metaNonce, headerNonce string, topLevelTransport, metaTransport any) map[string]any {
	t.Helper()
	wire := canonicalRequest("request", "mesh.ping", "trace-ts-meta-nonce", nil)
	delete(wire, "nonce")
	meta := map[string]any{"nonce": metaNonce}
	if metaTransport != nil {
		meta["transport"] = metaTransport
	}
	wire["meta"] = meta
	if topLevelTransport != nil {
		wire["transport"] = topLevelTransport
	}

	raw := canonicalWireEnvelope{
		Protocol:        wire["protocol"].(string),
		ContractVersion: wire["contractVersion"].(string),
		ID:              wire["id"].(string),
		CorrelationID:   wire["correlationId"].(string),
		Source:          wire["source"].(string),
		Target:          wire["target"].(string),
		Kind:            wire["kind"].(string),
		Capability:      wire["capability"].(string),
		Payload:         wire["payload"].(map[string]any),
		Timestamp:       wire["timestamp"].(int64),
		Transport:       topLevelTransport,
		Meta:            meta,
	}
	canonical, err := canonicalN01Bytes(raw, headerNonce)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(testSecret))
	_, _ = mac.Write(canonical)
	wire["hmac"] = hex.EncodeToString(mac.Sum(nil))
	return wire
}

func sendTypeScriptTransportEnvelope(t *testing.T, h *HTTPGateway, wire map[string]any, nonce string) *httptest.ResponseRecorder {
	t.Helper()
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
	req.Header.Set("x-soul-mesh-nonce", nonce)
	req.Header.Set("x-soul-mesh-hmac", wire["hmac"].(string))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHTTPGatewayAcceptsTypeScriptTransportMetaNonce(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret

	nonce := "typescript-meta-nonce-001"
	wire := signedTypeScriptMetaNonceRequest(t, nonce, nonce, nil, nil)
	rec := sendTypeScriptTransportEnvelope(t, h, wire, nonce)
	if rec.Code != http.StatusOK {
		t.Fatalf("TypeScript HTTP transport envelope was rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHTTPGatewayAcceptsTypeScriptTopLevelTransport(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret

	nonce := "typescript-top-level-transport-001"
	wire := signedTypeScriptMetaNonceRequest(t, nonce, nonce, "HTTP", nil)
	rec := sendTypeScriptTransportEnvelope(t, h, wire, nonce)
	if rec.Code != http.StatusOK {
		t.Fatalf("TypeScript top-level transport was rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHTTPGatewayAcceptsLegacyMetaTransport(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret

	nonce := "legacy-meta-transport-001"
	wire := signedTypeScriptMetaNonceRequest(t, nonce, nonce, nil, "HTTP")
	rec := sendTypeScriptTransportEnvelope(t, h, wire, nonce)
	if rec.Code != http.StatusOK {
		t.Fatalf("legacy metadata transport was rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestHTTPGatewayRejectsTypeScriptMetaHeaderNonceMismatch(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret

	wire := signedTypeScriptMetaNonceRequest(t, "typescript-meta-nonce-a", "typescript-header-nonce-b", nil, nil)
	rec := sendTypeScriptTransportEnvelope(t, h, wire, "typescript-header-nonce-b")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("mismatched metadata/header nonce was not rejected: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
