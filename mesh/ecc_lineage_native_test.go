package mesh

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/divibisoul/Orquestrador-/agentarsenal"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

func TestECCLineageSignedNativeDiagnosticsDoNotTripCircuit(t *testing.T) {
	for env, out := range map[string]string{"SOUL_ECC_TEST_NODE": "N07_ECC_LINEAGE_NODE", "SOUL_ECC_TEST_BRIDGE": "N07_ECC_LINEAGE_BRIDGE", "SOUL_ECC_TEST_SOURCE": "N07_ECC_LINEAGE_SOURCE"} {
		v := os.Getenv(env)
		if v == "" {
			t.Skip("exact native ECC fixture required")
		}
		t.Setenv(out, v)
	}
	t.Setenv("N07_ECC_LINEAGE_BRIDGE_SHA256", agentarsenal.ECCLineageBridgeSHA)
	h := newTestGateway(t)
	h.Secret = testSecret
	if err := orchestrator.RegisterECCLineage(h.Engine, agentarsenal.NewECCLineageFromEnv()); err != nil {
		t.Fatal(err)
	}
	signed := func(op, corr string, payload map[string]any) testWire {
		t.Helper()
		wire := canonicalRequest("request", op, corr, nil)
		wire["source"] = "N06"
		wire["payload"] = payload
		encoded, _ := json.Marshal(wire)
		var w canonicalWireEnvelope
		if err := json.Unmarshal(encoded, &w); err != nil {
			t.Fatal(err)
		}
		canonical, err := canonicalN01Bytes(w, w.Nonce)
		if err != nil {
			t.Fatal(err)
		}
		mac := hmac.New(sha256.New, []byte(testSecret))
		mac.Write(canonical)
		req := httptest.NewRequest(http.MethodPost, "/api/soul-mesh", bytes.NewReader(encoded))
		req.Header.Set("x-soul-mesh-nonce", w.Nonce)
		req.Header.Set("x-soul-mesh-hmac", hex.EncodeToString(mac.Sum(nil)))
		result := httptest.NewRecorder()
		h.ServeHTTP(result, req)
		var out testWire
		if err := json.Unmarshal(result.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if result.Code != http.StatusOK || out.CorrelationID != corr || out.Target != "N06" {
			t.Fatalf("diagnostic transport %d %+v", result.Code, out)
		}
		envelope := protocol.MeshEnvelope{Version: protocol.SoulMeshVersion, ContractVersion: out.ContractVersion, MessageID: out.ID, Source: out.Source, Target: out.Target, Timestamp: out.Timestamp, Nonce: out.Nonce, CorrelationID: out.CorrelationID, Type: "TASK_RESULT", Payload: map[string]any{"capability": out.Capability, "payload": out.Payload}, HMAC: out.HMAC}
		if err := protocol.VerifyHMAC(envelope, testSecret, time.Now()); err != nil {
			t.Fatalf("signed receipt invalid: %v", err)
		}
		return out
	}
	receipt := func(out testWire) map[string]any {
		t.Helper()
		meta, ok := out.Payload["metadata"].(map[string]any)
		if !ok {
			t.Fatal(out)
		}
		var r map[string]any
		if err := json.Unmarshal([]byte(meta["ecc_lineage_receipt_json"].(string)), &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	first := signed(orchestrator.ECCLineageOperation, "ecc-native-baseline", map[string]any{"mode": "baseline"})
	if r := receipt(first); first.Payload["status"] != "ok" || r["status"] != "SOURCE_PIN_BASELINE_ALIGNED" || r["hooks_executed"] != float64(0) {
		t.Fatal(first)
	}
	var hcfg, meta map[string]any
	for file, out := range map[string]*map[string]any{"hooks/hooks.json": &hcfg, "hooks/hooks.metadata.json": &meta} {
		b, err := os.ReadFile(filepath.Join(os.Getenv("SOUL_ECC_TEST_SOURCE"), file))
		if err != nil || json.Unmarshal(b, out) != nil {
			t.Fatal("fixture unavailable")
		}
	}
	hcfg["hooks"].(map[string]any)["PreToolUse"].([]any)[0].(map[string]any)["hooks"].([]any)[0].(map[string]any)["command"] = "synthetic marker; no execution"
	for i := 0; i < 4; i++ {
		out := signed(orchestrator.ECCLineageOperation, fmt.Sprintf("ecc-drift-%d", i), map[string]any{"mode": "verify", "hooks_config": hcfg, "metadata": meta})
		if r := receipt(out); out.Payload["status"] != "blocked" || r["status"] != "DRIFT_DETECTED" || r["lineage_valid"] != false || r["hooks_executed"] != float64(0) {
			t.Fatal(out)
		}
	}
	final := signed("neural.forward@1.0.0", "ecc-native-neural-after", map[string]any{"values": []float64{1, 2, 3, 4, 5, 6, 7, 8}})
	if final.Payload["status"] != "ok" {
		t.Fatalf("diagnostic blocked unrelated work: %+v", final)
	}
}
