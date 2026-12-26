package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/divibisoul/Orquestrador-/protocol"
)

func decodeFieldReport(t *testing.T, result protocol.Result) map[string]any {
	t.Helper()
	raw := result.Metadata["field_report_json"]
	report, err := DecodeFieldDiscoveryReport(raw)
	if err != nil {
		t.Fatal(err)
	}
	return report
}

func TestFieldDiscoveryRelatesNativePeersSARAAndExternalProviders(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	saraStateCalls := 0
	externalCalls := 0
	discoverCalls := 0
	err := RegisterFieldDiscoveryOperation(e, FieldDiscoverySources{
		PeerNuclei:     []string{"N01", "N02"},
		PeerConfigured: func(nucleus string) bool { return nucleus == "N01" },
		DiscoverPeer: func(_ context.Context, nucleus string) (map[string]any, error) {
			discoverCalls++
			if nucleus != "N01" {
				return nil, errors.New("unexpected unconfigured peer probe")
			}
			return map[string]any{
				"identity":               "N01",
				"executableCapabilities": []any{"android.device_info@1.0.0", "mesh.discovery@1.0.0"},
			}, nil
		},
		SARAConfigured: true,
		SARACapabilities: func(_ context.Context, correlation string) (map[string]any, error) {
			if correlation != "field-correlation" {
				t.Fatalf("SARA correlation lost: %s", correlation)
			}
			return map[string]any{"ready": true, "memory_layers": map[string]any{"working": "process_ram"}}, nil
		},
		SARAState: func(context.Context, string) (map[string]any, error) {
			saraStateCalls++
			return map[string]any{"state": "sensitive-state"}, nil
		},
		ExternalDescribe: func(_ context.Context, correlation string) (map[string]any, error) {
			externalCalls++
			if correlation != "field-correlation" {
				t.Fatalf("external registry correlation lost: %s", correlation)
			}
			return map[string]any{"provider_count": 16, "execution_default": false}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", FieldDiscoveryOperation, nil)
	message.CorrelationID = "field-correlation"
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || result.Metadata["field_overall_state"] != "PARTIAL" {
		t.Fatalf("unexpected discovery status: %+v", result)
	}
	if result.Metadata["soul_field_discovery_state"] != "PARTIAL" || result.Metadata["soul_field_snapshot_json"] != result.Metadata["field_report_json"] {
		t.Fatalf("shared preflight snapshot metadata missing: %+v", result.Metadata)
	}
	report := decodeFieldReport(t, result)
	if report["overall_state"] != "PARTIAL" {
		t.Fatalf("unconfigured peer was hidden instead of preserved: %+v", report)
	}
	if report["overall_state_semantics"] == nil {
		t.Fatalf("field completeness semantics must not imply every provider is executable: %+v", report)
	}
	peers, ok := report["native_peer_relations"].([]any)
	if !ok || len(peers) != 2 {
		t.Fatalf("expected both native peer slots, got %#v", report["native_peer_relations"])
	}
	first := peers[0].(map[string]any)
	second := peers[1].(map[string]any)
	if first["state"] != "REAL" || second["state"] != "BLOCKED" {
		t.Fatalf("peer states not distinguished: %#v %#v", first, second)
	}
	if discoverCalls != 1 || saraStateCalls != 0 || externalCalls != 1 {
		t.Fatalf("unexpected discovery side effects: peers=%d sara_state=%d external=%d", discoverCalls, saraStateCalls, externalCalls)
	}
	sara := report["sara_relation"].(map[string]any)
	if sara["state"] != "REAL" || sara["state_readback"] != "NOT_REQUESTED" {
		t.Fatalf("SARA capability relation incorrect: %#v", sara)
	}
	external := report["external_provider_relation"].(map[string]any)
	if external["state"] != "REAL" {
		t.Fatalf("external provider inventory not observed: %#v", external)
	}
	semantics := report["semantics"].(map[string]any)
	if semantics["discovery_is_not_execution"] != true || semantics["declared_is_not_executable"] != true {
		t.Fatalf("discovery/execution distinction missing: %#v", semantics)
	}
	fruit := report["fruit"].(map[string]any)
	if fruit["kind"] != "federated-field-discovery-snapshot" || fruit["persistence_state"] != "NOT_PERSISTED_BY_DISCOVERY_OPERATION" {
		t.Fatalf("discovery fruit persistence state must remain explicit: %#v", fruit)
	}
}

func TestFieldDiscoveryIncludesSARAStateOnlyWhenExplicitlyRequested(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	stateCalls := 0
	err := RegisterFieldDiscoveryOperation(e, FieldDiscoverySources{
		SARAConfigured: true,
		SARACapabilities: func(context.Context, string) (map[string]any, error) {
			return map[string]any{"ready": true}, nil
		},
		SARAState: func(context.Context, string) (map[string]any, error) {
			stateCalls++
			return map[string]any{"state": "explicitly-requested"}, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", FieldDiscoveryOperation, nil)
	message.Metadata["include_state"] = "true"
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	report := decodeFieldReport(t, result)
	sara := report["sara_relation"].(map[string]any)
	if stateCalls != 1 || sara["state_readback"] != "REAL" {
		t.Fatalf("explicit state readback not performed: calls=%d sara=%#v", stateCalls, sara)
	}
	if sara["state_snapshot"].(map[string]any)["state"] != "explicitly-requested" {
		t.Fatalf("state readback content missing: %#v", sara)
	}
}

func TestFieldDiscoveryMarksUnavailableRelationsWithoutInventingPresence(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())

	err := RegisterFieldDiscoveryOperation(e, FieldDiscoverySources{
		PeerNuclei:     []string{"N01"},
		PeerConfigured: func(string) bool { return true },
		DiscoverPeer: func(context.Context, string) (map[string]any, error) {
			return nil, errors.New("connection refused")
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", FieldDiscoveryOperation, nil)
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	report := decodeFieldReport(t, result)
	peers := report["native_peer_relations"].([]any)
	if peers[0].(map[string]any)["state"] != "UNMEASURABLE" {
		t.Fatalf("failed peer probe must be UNMEASURABLE: %#v", peers[0])
	}
	if report["overall_state"] != "PARTIAL" {
		t.Fatalf("missing sources must produce a partial field snapshot: %#v", report)
	}
	if _, err := json.Marshal(report); err != nil {
		t.Fatal(err)
	}
}

func TestRegisterFieldDiscoveryRejectsDuplicatePeerIdentity(t *testing.T) {
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())
	err := RegisterFieldDiscoveryOperation(e, FieldDiscoverySources{
		PeerNuclei:   []string{"N01", " n01 "},
		DiscoverPeer: func(context.Context, string) (map[string]any, error) { return nil, nil },
	})
	if err == nil {
		t.Fatal("duplicate peer identity must be rejected")
	}
}
