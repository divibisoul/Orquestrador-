package mesh

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
)

const testSecret = "0123456789abcdef0123456789abcdef"

type testWire struct {
	Protocol        string         `json:"protocol"`
	ContractVersion string         `json:"contractVersion"`
	ID              string         `json:"id"`
	CorrelationID   string         `json:"correlationId"`
	Source          string         `json:"source"`
	Target          string         `json:"target"`
	Kind            string         `json:"kind"`
	Capability      string         `json:"capability"`
	Payload         map[string]any `json:"payload"`
	Timestamp       int64          `json:"timestamp"`
	Nonce           string         `json:"nonce"`
	HMAC            string         `json:"hmac"`
}

func newTestGateway(t *testing.T) *HTTPGateway {
	t.Helper()
	t.Setenv("N07_MESH_HMAC_SECRET", "")
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "true")
	n, err := neural.New(8, .05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(.10, 32)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpuCompat.New(nil)
	g.Discover()
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	return NewHTTPGateway(e)
}
func canonicalRequest(kind, capability, correlation string, values []float64) map[string]any {
	payload := map[string]any{}
	if values != nil {
		payload["values"] = values
	}
	return map[string]any{"protocol": "soul-mesh/1", "contractVersion": "1.1.0", "id": protocol.NewTraceID(), "correlationId": correlation, "source": "N01", "target": "N07", "kind": kind, "capability": capability, "payload": payload, "timestamp": time.Now().UnixMilli(), "nonce": protocol.NewTraceID()}
}
func postWire(t *testing.T, h http.Handler, wire map[string]any) (testWire, int) {
	return postWireWithHeaders(t, h, wire, nil)
}

func postWireWithHeaders(t *testing.T, h http.Handler, wire map[string]any, headers map[string]string) (testWire, int) {
	t.Helper()
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out testWire
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out, rec.Code
}
func TestHTTPGatewayPingAndDescribe(t *testing.T) {
	h := newTestGateway(t)
	ping := canonicalRequest("request", "mesh.ping", "trace-ping", nil)
	got, code := postWire(t, h, ping)
	if code != http.StatusOK || got.CorrelationID != "trace-ping" || got.Source != "N07" || got.Target != "N01" || got.Kind != "response" || got.Capability != "mesh.ping" || got.ContractVersion != "1.1.0" {
		t.Fatalf("unexpected ping response: code=%d envelope=%+v", code, got)
	}
	describe := canonicalRequest("request", "mesh.describe", "trace-describe", nil)
	got, code = postWire(t, h, describe)
	if code != http.StatusOK || got.CorrelationID != "trace-describe" || got.Kind != "response" {
		t.Fatalf("unexpected describe response: code=%d envelope=%+v", code, got)
	}
}
func TestHTTPGatewayExecutesRealNeuralCapability(t *testing.T) {
	h := newTestGateway(t)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h.Secret = testSecret
	wire := canonicalRequest("request", "neural.forward", "trace-neural", []float64{1, 2, 3, 4, 5, 6, 7, 8})
	raw := canonicalWireEnvelope{Protocol: wire["protocol"].(string), ContractVersion: wire["contractVersion"].(string), ID: wire["id"].(string), CorrelationID: wire["correlationId"].(string), Source: wire["source"].(string), Target: wire["target"].(string), Kind: wire["kind"].(string), Capability: wire["capability"].(string), Payload: wire["payload"].(map[string]any), Timestamp: wire["timestamp"].(int64), Nonce: wire["nonce"].(string)}
	canonical, err := canonicalN01Bytes(raw, raw.Nonce)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(testSecret))
	_, _ = mac.Write(canonical)
	headers := map[string]string{"x-soul-mesh-nonce": raw.Nonce, "x-soul-mesh-hmac": hex.EncodeToString(mac.Sum(nil))}
	got, code := postWireWithHeaders(t, h, wire, headers)
	if code != http.StatusOK || got.CorrelationID != "trace-neural" || got.Kind != "response" {
		t.Fatalf("unexpected neural response: code=%d envelope=%+v", code, got)
	}
	values, ok := got.Payload["values"].([]any)
	if !ok || len(values) != 8 {
		t.Fatalf("expected eight neural outputs, got %#v", got.Payload["values"])
	}
	if got.Payload["status"] != "ok" {
		t.Fatalf("expected successful execution, got %#v", got.Payload["status"])
	}
	responseEnvelope := protocol.MeshEnvelope{
		Version: protocol.SoulMeshVersion, ContractVersion: got.ContractVersion,
		MessageID: got.ID, CorrelationID: got.CorrelationID,
		Source: got.Source, Target: got.Target, Timestamp: got.Timestamp,
		Nonce: got.Nonce, Type: "TASK_RESULT", HMAC: got.HMAC,
		Payload: map[string]any{"capability": got.Capability, "payload": got.Payload},
	}
	if err := protocol.VerifyHMAC(responseEnvelope, testSecret, time.Now()); err != nil {
		t.Fatalf("authenticated response must be signed with the configured request key: %v", err)
	}
}
func TestHTTPGatewayPreservesTraceIdentity(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", "neural.forward", "trace-preserved", []float64{1, 2, 3, 4, 5, 6, 7, 8})
	got, code := postWire(t, h, wire)
	if code != http.StatusOK || got.CorrelationID != "trace-preserved" {
		t.Fatalf("correlation identity was not preserved: code=%d envelope=%+v", code, got)
	}
}
func TestHTTPGatewayHMACAuthentication(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret
	wire := canonicalRequest("request", "mesh.ping", "trace-header-hmac", nil)
	raw := canonicalWireEnvelope{Protocol: wire["protocol"].(string), ContractVersion: wire["contractVersion"].(string), ID: wire["id"].(string), CorrelationID: wire["correlationId"].(string), Source: wire["source"].(string), Target: wire["target"].(string), Kind: wire["kind"].(string), Capability: wire["capability"].(string), Payload: wire["payload"].(map[string]any), Timestamp: wire["timestamp"].(int64), Nonce: wire["nonce"].(string)}
	canonical, err := canonicalN01Bytes(raw, raw.Nonce)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(testSecret))
	_, _ = mac.Write(canonical)
	wire["hmac"] = hex.EncodeToString(mac.Sum(nil))
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
	req.Header.Set("x-soul-mesh-nonce", raw.Nonce)
	req.Header.Set("x-soul-mesh-hmac", wire["hmac"].(string))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected N01-style HMAC request to succeed, got %d: %s", rec.Code, rec.Body.String())
	}
}
func TestHTTPGatewayRejectsHeaderReplay(t *testing.T) {
	t.Setenv("N07_MESH_HMAC_SECRET", testSecret)
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	h := newTestGateway(t)
	h.Secret = testSecret
	wire := canonicalRequest("request", "mesh.ping", "trace-replay", nil)
	raw := canonicalWireEnvelope{Protocol: wire["protocol"].(string), ContractVersion: wire["contractVersion"].(string), ID: wire["id"].(string), CorrelationID: wire["correlationId"].(string), Source: wire["source"].(string), Target: wire["target"].(string), Kind: wire["kind"].(string), Capability: wire["capability"].(string), Payload: wire["payload"].(map[string]any), Timestamp: wire["timestamp"].(int64), Nonce: wire["nonce"].(string)}
	canonical, err := canonicalN01Bytes(raw, raw.Nonce)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(testSecret))
	_, _ = mac.Write(canonical)
	sig := hex.EncodeToString(mac.Sum(nil))
	body, _ := json.Marshal(wire)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
		req.Header.Set("x-soul-mesh-nonce", raw.Nonce)
		req.Header.Set("x-soul-mesh-hmac", sig)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusOK {
			t.Fatalf("first authenticated request failed: %d", rec.Code)
		}
		if i == 1 && rec.Code != http.StatusUnauthorized {
			t.Fatalf("replayed request was accepted: %d", rec.Code)
		}
	}
}
func TestHTTPGatewayRejectsWrongContract(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", "mesh.ping", "trace-bad", nil)
	wire["contractVersion"] = "9.9.9"
	got, code := postWire(t, h, wire)
	if code != http.StatusBadRequest || got.Payload["error"] == nil {
		t.Fatalf("expected contract rejection, code=%d envelope=%+v", code, got)
	}
}
func TestHTTPGatewayRejectsUnauthenticatedWhenLocalModeDisabled(t *testing.T) {
	t.Setenv("N07_MESH_ALLOW_UNAUTH_LOCAL", "false")
	t.Setenv("N07_MESH_HMAC_SECRET", "")
	h := newTestGateway(t)
	h.AllowUnauthenticatedLocal = false
	wire := canonicalRequest("request", "mesh.ping", "trace-auth", nil)
	_, code := postWire(t, h, wire)
	if code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized response, got %d", code)
	}
}
func TestHTTPGatewayHonorsContextCancellation(t *testing.T) {
	h := newTestGateway(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	wire := canonicalRequest("request", "neural.forward", "trace-cancel", []float64{1, 2, 3, 4, 5, 6, 7, 8})
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body)).WithContext(ctx)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatal("cancelled request must not be reported as a successful request")
	}
}

func TestCanonicalTypeAndKindPreserveEvent(t *testing.T) {
	wire := canonicalWireEnvelope{Kind: "event"}
	if got := canonicalType(wire); got != "EVENT" {
		t.Fatalf("expected EVENT type, got %q", got)
	}
	wire = canonicalWireEnvelope{Type: "EVENT"}
	if got := canonicalKind(wire); got != "event" {
		t.Fatalf("expected event kind, got %q", got)
	}
}

func TestHTTPGatewayAcceptsStructuredRGOEventAlias(t *testing.T) {
	attestationSecret := "test-n07-authority-attestation-secret-over-32-bytes"
	t.Setenv("N07_MESH_AUTHORITY_ATTESTATION_SECRET", attestationSecret)
	h := newTestGateway(t)
	peerSecret := "test-n02-peer-hmac-secret-with-more-than-32-bytes"
	verifier, err := NewHMACPeerIdentityVerifier(map[string]PeerCredential{
		"N02": {
			HMACSecret:          peerSecret,
			AllowedTargets:      []string{"N07"},
			AllowedCapabilities: []string{"rgo.finding.ingest"},
			AuthorizationRef:    "AUTHZ-N02-RGO",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h.PeerIdentityVerifier = verifier
	err = h.Engine.Register("rgo.finding.ingest@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["authenticated_source"] != "N02" || message.Metadata["authorization_ref"] != "AUTHZ-N02-RGO" {
			return protocol.Result{}, errors.New("verified peer authority metadata missing")
		}
		timestamp, err := strconv.ParseInt(message.Metadata["mesh_timestamp"], 10, 64)
		if err != nil {
			return protocol.Result{}, err
		}
		attestation := protocol.PeerAuthorityAttestation{
			Source:           message.Metadata["authenticated_source"],
			Target:           message.Metadata["authenticated_target"],
			Capability:       message.Metadata["authorized_capability"],
			AuthorizationRef: message.Metadata["authorization_ref"],
			Method:           message.Metadata["peer_identity_method"],
			CorrelationID:    message.CorrelationID,
			Timestamp:        timestamp,
			Nonce:            message.Metadata["mesh_nonce"],
		}
		if err := protocol.VerifyPeerAuthorityAttestation(attestation, attestationSecret, message.Metadata["peer_authority_attestation"], time.Now()); err != nil {
			return protocol.Result{}, err
		}
		raw := message.Metadata["rgo_envelope_json"]
		if raw == "" {
			return protocol.Result{}, errors.New("rgo envelope metadata missing")
		}
		var payload map[string]any
		if err := json.Unmarshal([]byte(raw), &payload); err != nil {
			return protocol.Result{}, err
		}
		findingID, _ := payload["finding_id"].(string)
		return protocol.Result{Status: "ok", Metadata: map[string]string{
			"finding_id": findingID,
			"mesh_kind":  message.Metadata["mesh_kind"],
		}}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	wire := canonicalRequest("event", "rgo.finding.ingest", "trace-rgo-event", nil)
	delete(wire, "type")
	wire["source"] = "N02"
	wire["target"] = "N07"
	wire["payload"] = map[string]any{
		"finding_id": "RGO-FINDING-001",
		"source":     map[string]any{"system": "SOUL", "module": "N02", "version": "1.0.0"},
		"failure":    map[string]any{"title": "Evidence-backed test finding"},
	}
	headers := signWireForPeer(t, wire, peerSecret)
	got, code := postWireWithHeaders(t, h, wire, headers)
	if code != http.StatusOK || got.Kind != "response" || got.CorrelationID != "trace-rgo-event" {
		t.Fatalf("unexpected RGO event response: code=%d envelope=%+v", code, got)
	}
	if got.Payload["status"] != "ok" {
		t.Fatalf("expected successful RGO event dispatch, got %#v", got.Payload)
	}
	metadata, ok := got.Payload["metadata"].(map[string]any)
	if !ok || metadata["finding_id"] != "RGO-FINDING-001" || metadata["mesh_kind"] != "event" {
		t.Fatalf("RGO event metadata was not preserved: %#v", got.Payload["metadata"])
	}
}

func signWireForPeer(t *testing.T, wire map[string]any, secret string) map[string]string {
	t.Helper()
	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	var canonical canonicalWireEnvelope
	if err := json.Unmarshal(raw, &canonical); err != nil {
		t.Fatal(err)
	}
	nonce := canonical.Nonce
	if nonce == "" {
		t.Fatal("canonical Mesh nonce is required for peer signing")
	}
	unsigned, err := canonicalN01Bytes(canonical, nonce)
	if err != nil {
		t.Fatal(err)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(unsigned)
	return map[string]string{
		"x-soul-mesh-nonce": nonce,
		"x-soul-mesh-hmac":  hex.EncodeToString(mac.Sum(nil)),
	}
}

func peerProofForWire(t *testing.T, wire map[string]any, secret string) PeerIdentityProof {
	t.Helper()
	headers := signWireForPeer(t, wire, secret)
	raw, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	var canonical canonicalWireEnvelope
	if err := json.Unmarshal(raw, &canonical); err != nil {
		t.Fatal(err)
	}
	unsigned, err := canonicalN01Bytes(canonical, headers["x-soul-mesh-nonce"])
	if err != nil {
		t.Fatal(err)
	}
	return PeerIdentityProof{
		Source: canonical.Source, Target: canonical.Target, Capability: canonicalCapability(canonical),
		SignedPayload: unsigned, Signature: headers["x-soul-mesh-hmac"],
		Nonce: headers["x-soul-mesh-nonce"], Timestamp: canonical.Timestamp,
	}
}

func TestHTTPGatewayBlocksRGOWithoutPeerIdentityVerifier(t *testing.T) {
	h := newTestGateway(t)
	sharedSecret := "legacy-shared-mesh-secret-with-more-than-32-bytes"
	h.Secret = sharedSecret
	wire := canonicalRequest("event", "rgo.finding.ingest", "trace-rgo-no-peer", nil)
	delete(wire, "type")
	wire["source"] = "N02"
	wire["target"] = "N07"
	wire["payload"] = map[string]any{"finding_id": "RGO-FINDING-002"}
	headers := signWireForPeer(t, wire, sharedSecret)
	got, code := postWireWithHeaders(t, h, wire, headers)
	if code != http.StatusUnauthorized || got.Kind != "error" {
		t.Fatalf("RGO must fail closed without peer identity verifier: code=%d envelope=%+v", code, got)
	}
}

func TestHTTPGatewayBlocksRGOWithoutN07AttestationSecret(t *testing.T) {
	t.Setenv("N07_MESH_AUTHORITY_ATTESTATION_SECRET", "")
	h := newTestGateway(t)
	peerSecret := "test-n02-peer-hmac-secret-with-more-than-32-bytes"
	verifier, err := NewHMACPeerIdentityVerifier(map[string]PeerCredential{
		"N02": {
			HMACSecret:          peerSecret,
			AllowedTargets:      []string{"N07"},
			AllowedCapabilities: []string{"rgo.finding.ingest"},
			AuthorizationRef:    "AUTHZ-N02-RGO",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	h.PeerIdentityVerifier = verifier
	wire := canonicalRequest("event", "rgo.finding.ingest", "trace-rgo-no-attestation", nil)
	delete(wire, "type")
	wire["source"] = "N02"
	wire["target"] = "N07"
	wire["payload"] = map[string]any{"finding_id": "RGO-FINDING-003"}
	headers := signWireForPeer(t, wire, peerSecret)
	got, code := postWireWithHeaders(t, h, wire, headers)
	if code != http.StatusUnauthorized || got.Kind != "error" {
		t.Fatalf("RGO must fail closed without N07 authority attestation secret: code=%d envelope=%+v", code, got)
	}
}

func TestHMACPeerIdentityVerifierBindsSourceTargetAndCapability(t *testing.T) {
	secretN02 := "test-n02-peer-hmac-secret-with-more-than-32-bytes"
	secretN05 := "test-n05-peer-hmac-secret-with-more-than-32-bytes"
	verifier, err := NewHMACPeerIdentityVerifier(map[string]PeerCredential{
		"N02": {HMACSecret: secretN02, AllowedTargets: []string{"N07"}, AllowedCapabilities: []string{"rgo.finding.ingest"}, AuthorizationRef: "AUTHZ-N02-RGO"},
		"N05": {HMACSecret: secretN05, AllowedTargets: []string{"N07"}, AllowedCapabilities: []string{"rgo.finding.ingest"}, AuthorizationRef: "AUTHZ-N05-RGO"},
	})
	if err != nil {
		t.Fatal(err)
	}
	wire := canonicalRequest("event", "rgo.finding.ingest", "trace-peer-auth", nil)
	delete(wire, "type")
	wire["source"] = "N02"
	wire["target"] = "N07"
	verified, err := verifier.Verify(peerProofForWire(t, wire, secretN02))
	if err != nil || verified.ID != "N02" {
		t.Fatalf("expected N02 identity verification, got %+v err=%v", verified, err)
	}

	spoofed := canonicalRequest("event", "rgo.finding.ingest", "trace-peer-spoof", nil)
	delete(spoofed, "type")
	spoofed["source"] = "N05"
	spoofed["target"] = "N07"
	if _, err := verifier.Verify(peerProofForWire(t, spoofed, secretN02)); err == nil {
		t.Fatal("source spoofing must fail because N05 has a different peer key")
	}

	unauthorized := canonicalRequest("event", "rgo.trinity.process@1.0.0", "trace-peer-capability", nil)
	delete(unauthorized, "type")
	unauthorized["source"] = "N02"
	unauthorized["target"] = "N07"
	if _, err := verifier.Verify(peerProofForWire(t, unauthorized, secretN02)); err == nil {
		t.Fatal("capability outside peer allowlist must be rejected")
	}

	wrongTarget := canonicalRequest("event", "rgo.finding.ingest", "trace-peer-target", nil)
	delete(wrongTarget, "type")
	wrongTarget["source"] = "N02"
	wrongTarget["target"] = "N06"
	if _, err := verifier.Verify(peerProofForWire(t, wrongTarget, secretN02)); err == nil {
		t.Fatal("target outside peer allowlist must be rejected")
	}
}

func TestCopyStructuredSuperGPUMetadata(t *testing.T) {
	metadata := map[string]string{}
	err := copyStructuredCapabilityMetadata(metadata, "mesh.supergpu.execute@1.0.0", map[string]any{
		"values": []any{2.0, 3.0},
		"metadata": map[string]any{
			"operation":           "square",
			"device":              "gpu-0",
			"require_accelerator": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if metadata["operation"] != "square" || metadata["device"] != "gpu-0" || metadata["require_accelerator"] != "true" {
		t.Fatalf("unexpected metadata: %#v", metadata)
	}
}

func TestCopyStructuredSuperAGIFabricMetadata(t *testing.T) {
	metadata := map[string]string{}
	err := copyStructuredCapabilityMetadata(metadata, "superagi.fabric.execute@1.0.0", map[string]any{
		"agent_provider": "crewai",
		"goal":           "prepare accelerated work",
		"roles":          []any{"planner", "executor"},
		"compute_values": []any{2.0, 3.0},
		"metadata": map[string]any{
			"agent_mode":          "multiagent-facade",
			"compute_operation":   "square",
			"require_accelerator": true,
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if metadata["agent_provider"] != "crewai" || metadata["goal"] != "prepare accelerated work" {
		t.Fatalf("unexpected fabric metadata: %#v", metadata)
	}
	if metadata["compute_values_json"] != "[2,3]" {
		t.Fatalf("unexpected compute values: %s", metadata["compute_values_json"])
	}
}
