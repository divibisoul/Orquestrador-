package backend

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestVagusReceiptPreservesCanonicalResult(t *testing.T) {
	calls := 0
	observed := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		json.NewEncoder(w).Encode(map[string]any{"operation": "vagus", "event": map[string]any{"id": "m1", "event_id": "m1", "correlation_id": "c1", "source_module": "G7", "target_module": "G0", "event_type": "gpu.result", "payload": map[string]any{"private": "not-exported"}}})
	}))
	defer s.Close()
	p := &SARAProxy{BaseURL: s.URL, Token: "test", Client: s.Client()}
	p.VagusReceiptObserver = func(_ context.Context, r VagusReceipt) error {
		observed++
		if r.MessageID != "m1" || r.CorrelationID != "c1" || r.Source != "G7" || r.Target != "G0" || r.Type != "gpu.result" {
			t.Fatalf("wrong receipt: %+v", r)
		}
		return errors.New("broker unavailable")
	}
	e := map[string]any{"message_id": "m1", "correlation_id": "c1", "source": "G7", "target": "G0", "type": "gpu.result"}
	out, err := p.PublishVagus(context.Background(), e, "c1")
	if err != nil || out["operation"] != "vagus" || calls != 1 || observed != 1 || out["vagus_receipt_transport"] != "UNCONFIRMED" {
		t.Fatalf("canonical result/transport conflated: %v %v %d %d", out, err, calls, observed)
	}
}
func TestVagusReceiptRejectsMismatchedIdentity(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]any{"operation": "vagus", "event": map[string]any{"id": "wrong", "event_id": "wrong", "correlation_id": "c1", "source_module": "G7", "target_module": "G0", "event_type": "gpu.result"}})
	}))
	defer s.Close()
	p := &SARAProxy{BaseURL: s.URL, Token: "test", Client: s.Client(), VagusReceiptObserver: func(context.Context, VagusReceipt) error { t.Fatal("forged receipt observed"); return nil }}
	out, err := p.PublishVagus(context.Background(), map[string]any{"message_id": "m1", "correlation_id": "c1", "source": "G7", "target": "G0", "type": "gpu.result"}, "c1")
	if err != nil || out["vagus_receipt_transport"] != "IDENTITY_UNVERIFIED" {
		t.Fatalf("%v %v", out, err)
	}
}

func TestVagusReceiptUsesActiveMeshWithoutDirectFallback(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	calls := 0
	observed := 0
	p := &SARAProxy{}
	err := p.ConfigureMeshFromEnv(func(_ context.Context, target, capability string, payload map[string]any, correlation string) (map[string]any, error) {
		calls++
		if target != "N01" || capability != "sara.vagus.publish@1.0.0" || correlation != "c1" || payload["message_id"] != "m1" {
			t.Fatalf("unexpected relay %s %s %s %v", target, capability, correlation, payload)
		}
		return map[string]any{"payload": map[string]any{
			"contract": "soul.sara.mesh-relay/1", "owner": "SARA", "provider": "SARA",
			"gateway": "N01", "capability": capability, "correlationId": correlation,
			"upstreamCorrelationVerified": true, "payload": map[string]any{"operation": "vagus",
				"event": map[string]any{"id": "m1", "event_id": "m1", "correlation_id": "c1", "source_module": "G7", "target_module": "G0", "event_type": "gpu.result"}},
		}}, nil
	}, true)
	if err != nil {
		t.Fatal(err)
	}
	p.VagusReceiptObserver = func(_ context.Context, r VagusReceipt) error {
		observed++
		if r.MessageID != "m1" || r.CorrelationID != "c1" {
			t.Fatalf("bad receipt %+v", r)
		}
		return nil
	}
	event := map[string]any{"message_id": "m1", "correlation_id": "c1", "source": "G7", "target": "G0", "type": "gpu.result"}
	out, err := p.PublishVagus(context.Background(), event, "c1")
	if err != nil || calls != 1 || observed != 1 || out["vagus_receipt_transport"] != "BROKER_ACKNOWLEDGED" {
		t.Fatalf("active relay broken: %v %v calls=%d receipts=%d", out, err, calls, observed)
	}
}
