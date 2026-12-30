package mesh

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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
	t.Helper()
	body, err := json.Marshal(wire)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(body))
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
	wire := canonicalRequest("request", "neural.forward", "trace-neural", []float64{1, 2, 3, 4, 5, 6, 7, 8})
	got, code := postWire(t, h, wire)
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

func TestCCROGatewayUsesStructuredPayloadNotCallerMetadata(t *testing.T) {
	h := newTestGateway(t)
	defer h.Engine.Shutdown(context.Background())
	if err := h.Engine.Register("sara.ccro.transition@1.0.0", func(_ context.Context, m protocol.Message) (protocol.Result, error) {
		var body map[string]any
		if err := json.Unmarshal([]byte(m.Metadata["sara_ccro_json"]), &body); err != nil || body["current_state"] != "IDENTIFIED" {
			t.Fatalf("structured CCRO request lost: body=%#v err=%v", body, err)
		}
		return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	wire := canonicalRequest("request", "sara.ccro.transition@1.0.0", "ccro-structured-test", nil)
	wire["payload"] = map[string]any{"current_state": "IDENTIFIED", "next_state": "INVESTIGATED", "evidence": map[string]any{"origin": "fixture"}}
	wire["metadata"] = map[string]string{"sara_ccro_json": `{"current_state":"WRONG"}`}
	h.Secret = testSecret
	encoded, _ := json.Marshal(wire)
	var raw canonicalWireEnvelope
	if err := json.Unmarshal(encoded, &raw); err != nil {
		t.Fatal(err)
	}
	canonical, err := canonicalN01Bytes(raw, raw.Nonce)
	if err != nil {
		t.Fatal(err)
	}
	signature := hmac.New(sha256.New, []byte(testSecret))
	signature.Write(canonical)
	req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(encoded))
	req.Header.Set("x-soul-mesh-nonce", raw.Nonce)
	req.Header.Set("x-soul-mesh-hmac", hex.EncodeToString(signature.Sum(nil)))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var out testWire
	if err := json.NewDecoder(rec.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	code := rec.Code
	if code != 200 || out.Payload["status"] != "ok" {
		t.Fatalf("%d %+v", code, out)
	}
}

func TestLocalAgentFruitRequiresMeshAuthentication(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", orchestrator.LocalAgentFruitOperation, "local-agent-no-auth", nil)
	wire["payload"] = map[string]any{"mode": "produce", "a": 3, "b": 4, "consumer": "N03"}
	if _, code := postWire(t, h, wire); code != http.StatusForbidden {
		t.Fatalf("local unauth must not execute agent: %d", code)
	}
	h.Secret = testSecret
	if _, code := postWire(t, h, wire); code != http.StatusUnauthorized {
		t.Fatalf("unsigned request must fail: %d", code)
	}
}

func TestCrewReceiptAuditRequiresMeshAuthentication(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", orchestrator.LocalCrewReceiptAuditOperation, "crew-no-auth", nil)
	wire["payload"] = map[string]any{"child_fruit": "forged"}
	if _, code := postWire(t, h, wire); code != http.StatusForbidden {
		t.Fatalf("unauthenticated local audit allowed: %d", code)
	}
	h.Secret = testSecret
	if _, code := postWire(t, h, wire); code != http.StatusUnauthorized {
		t.Fatalf("unsigned request allowed: %d", code)
	}
}

func TestRufloRegistryAuditRequiresMeshAuthentication(t *testing.T) {
	h := newTestGateway(t)
	wire := canonicalRequest("request", orchestrator.RufloRegistryAuditOperation, "ruflo-no-auth", nil)
	wire["payload"] = map[string]any{"agent_id": "n07.agent-arsenal"}
	if _, code := postWire(t, h, wire); code != http.StatusForbidden {
		t.Fatalf("unauthenticated local audit allowed: %d", code)
	}
	h.Secret = testSecret
	if _, code := postWire(t, h, wire); code != http.StatusUnauthorized {
		t.Fatalf("unsigned request allowed: %d", code)
	}
}
