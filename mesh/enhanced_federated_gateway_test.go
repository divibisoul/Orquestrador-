package mesh

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

func TestEnhancedFederatedGatewayConstruction(t *testing.T) {
	n, _ := neural.New(2, .1)
	c, _ := prefrontal.New(.1, 4)
	g := supergpu.New(nil)
	g.Discover()
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	gw := NewEnhancedFederatedHTTPGateway(e)
	if gw == nil || gw.base == nil {
		t.Fatal("enhanced gateway not initialized")
	}
	if len(e.Operations()) < 4 {
		t.Fatal("built-in operations missing")
	}
	if err := e.Shutdown(context.Background()); err != nil {
		t.Fatal(err)
	}
}
func TestFederatedGatewayBlocksSensitiveCapabilityFallback(t *testing.T) {
	base := newTestGateway(t)
	gateway := NewFederatedHTTPGateway(base.Engine)
	peerSecret := "test-n02-peer-hmac-secret-with-more-than-32-bytes"
	verifier, err := NewHMACPeerIdentityVerifier(map[string]PeerCredential{
		"N02": {
			HMACSecret:          peerSecret,
			AllowedTargets:      []string{"N07"},
			AllowedCapabilities: []string{"ccro.review.target@1.0.0"},
			AuthorizationRef:    "AUTHZ-N02-CCRO",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	gateway.base.PeerIdentityVerifier = verifier
	gateway.base.PeerIdentityConfigError = ""
	gateway.base.AuthorityAttestationSecret = "test-n07-authority-attestation-secret-over-32-bytes"
	gateway.base.AuthorityAttestationConfigError = ""
	wire := canonicalRequest("request", "ccro.review.target@1.0.0", "trace-ccro-no-fallback", nil)
	wire["source"] = "N02"
	wire["target"] = "N07"
	headers := signWireForPeer(t, wire, peerSecret)
	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mesh", bytes.NewReader(raw))
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, req)
	if response.Code != http.StatusForbidden {
		t.Fatalf("sensitive CCRO capability must not use generic fallback: status=%d body=%s", response.Code, response.Body.String())
	}
}

func TestEnhancedFederatedGatewayBlocksSensitiveNestedCapability(t *testing.T) {
	base := newTestGateway(t)
	gateway := NewEnhancedFederatedHTTPGateway(base.Engine)
	gateway.base.base.Secret = testSecret
	wire := canonicalRequest("request", "mesh.supergpu.parallel", "trace-nested-ccro", nil)
	wire["payload"] = map[string]any{
		"tasks": []any{
			map[string]any{"id": "sensitive-1", "capability": "ccro.review.target@1.0.0", "payload": map[string]any{}},
		},
	}
	headers := signWireForPeer(t, wire, testSecret)
	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/mesh", bytes.NewReader(raw))
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	response := httptest.NewRecorder()
	gateway.ServeHTTP(response, req)
	if response.Code != http.StatusForbidden {
		t.Fatalf("sensitive nested capability must require explicit delegation: status=%d body=%s", response.Code, response.Body.String())
	}
}
