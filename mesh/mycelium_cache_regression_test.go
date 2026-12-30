package mesh

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/protocol"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestMyceliumNestedCacheIsolation(t *testing.T) {
	p, _ := NewPeerClient(nil)
	p.discoveryCacheTTL = time.Minute
	original := map[string]any{"payload": map[string]any{"executableCapabilities": []any{"support.context"}}}
	p.storeDiscovery("N06", original)
	original["payload"].(map[string]any)["executableCapabilities"].([]any)[0] = "forged-from-source"
	cached, ok := p.discoveryFromCache("N06")
	if !ok {
		t.Fatal("missing cache")
	}
	values := cached["payload"].(map[string]any)["executableCapabilities"].([]any)
	if values[0] != "support.context" {
		t.Fatal("caller source mutated cached authorization")
	}
	values[0] = "forged-from-reader"
	next, _ := p.discoveryFromCache("N06")
	if next["payload"].(map[string]any)["executableCapabilities"].([]any)[0] != "support.context" {
		t.Fatal("reader mutated cached authorization")
	}
}
func TestMyceliumDiscoverFallsBackForExplicitCapabilityEvidence(t *testing.T) {
	const secret = "test-secret-mycelium-fallback-32-bytes"
	var descriptions atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req canonicalWireEnvelope
		if json.NewDecoder(r.Body).Decode(&req) != nil {
			t.Error("bad request")
			return
		}
		pl := map[string]any{"capabilities": []any{"support.context.rank@1.0.0"}}
		if req.Capability == "mesh.describe" {
			descriptions.Add(1)
			pl["executableCapabilities"] = []any{"support.context"}
		}
		out := protocol.MeshEnvelope{Version: protocol.SoulMeshVersion, ContractVersion: protocol.SoulMeshContractVersion, MessageID: protocol.NewTraceID(), Source: "N06", Target: "N07", Timestamp: time.Now().UnixMilli(), Nonce: protocol.NewTraceID(), CorrelationID: req.CorrelationID, Type: "TASK_RESULT", Payload: map[string]any{"capability": req.Capability, "payload": pl}}
		if err := protocol.SignHMAC(&out, secret); err != nil {
			t.Error(err)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"protocol": "soul-mesh/1", "contractVersion": out.ContractVersion, "id": out.MessageID, "correlationId": out.CorrelationID, "source": out.Source, "target": out.Target, "kind": "response", "capability": req.Capability, "payload": pl, "timestamp": out.Timestamp, "nonce": out.Nonce, "hmac": out.HMAC})
	}))
	defer server.Close()
	t.Setenv("SOUL_MESH_HMAC_SECRET", secret)
	t.Setenv("SOUL_MESH_N06_URL", server.URL)
	p, _ := NewPeerClient(nil)
	d, err := p.Discover(context.Background(), "N06")
	if err != nil || descriptions.Load() != 1 || !supportsExecutableCapability(d, "support.context") || supportsExecutableCapability(d, "support.context.rank@1.0.0") {
		t.Fatalf("explicit description not obtained or false authorization: %v %v", d, err)
	}
}
