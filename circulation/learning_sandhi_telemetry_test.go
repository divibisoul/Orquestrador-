package circulation

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"log"
	"strings"
	"testing"

	"github.com/divibisoul/Orquestrador-/learning"
)

// Fixture exercises the actual owner publisher and verifier, without invoking
// a new native learning effect. All receipt bytes/signatures are synthetic.
func TestLearningSandhiAuthenticatedReceiptTelemetry(t *testing.T) {
	const key = "fixture-only-observation-key-0123456789"
	const sensitiveMarker = "fixture-only-private-payload-not-for-logs"
	for _, tc := range []struct {
		name            string
		snapshot        any
		includeSnapshot bool
		badMAC          bool
		state           string
	}{
		{"present", strings.Repeat("a", 64), true, false, "AUTHENTICATED_RECEIPT_FIELD"},
		{"missing", nil, false, false, "NOT_EXPORTED_BY_RECEIPT"},
		{"malformed", "not-a-hash", true, false, "INVALID_OR_UNVERIFIED"},
		{"invalid-mac", strings.Repeat("a", 64), true, true, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			prior := log.Writer()
			log.SetOutput(&output)
			t.Cleanup(func() { log.SetOutput(prior) })
			var wireB64, wireMAC, requestHash, corrID, eventID string
			p, err := NewLearningSandhiPublisher(func(ctx context.Context, target, cap string, req map[string]any, corr string) (map[string]any, error) {
				packet := req["packet"].(map[string]any)
				raw, _ := base64.StdEncoding.Strict().DecodeString(packet["body_b64"].(string))
				var body map[string]any
				_ = json.Unmarshal(raw, &body)
				corrID, eventID, requestHash = corr, body["eventId"].(string), localHash(raw)
				fruit := map[string]any{"status": "SANDHI_COMMIT", "fruit_id": "fixture-fruit", "record_sha256": strings.Repeat("b", 64), "appended": true}
				if tc.includeSnapshot {
					fruit["snapshot_sha256"] = tc.snapshot
				}
				receipt := map[string]any{"origin": "N07", "target": "CCRO", "correlationId": corr, "eventId": eventID, "state": "CONSUMED", "bodySha256": requestHash, "ccro_validation": true, "sandhi": fruit,
					"private_marker":                    sensitiveMarker,
					"_n07_local_receipt_authentication": map[string]any{"source_verified": false, "scope": "UNTRUSTED_REMOTE_LOOKALIKE"}}
				b, _ := json.Marshal(receipt)
				wireB64 = base64.StdEncoding.EncodeToString(b)
				wireMAC = originProof(key, "N07", "CCRO", "/receipt", Event, corr, wireB64)
				if tc.badMAC {
					wireMAC = strings.Repeat("0", 64)
				}
				return map[string]any{"payload": map[string]any{"receipt_b64": wireB64, "consumerProof": wireMAC}}, nil
			}, key)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			p.Observe(learning.SandhiObservation{CycleID: strings.Repeat("1", 64), CorrelationID: "fixture-native-correlation", Operation: "neural.learn@1.0.0",
				InputHash: strings.Repeat("2", 64), ValidationHash: strings.Repeat("3", 64), EffectHash: strings.Repeat("4", 64), InputCount: 8, TargetCount: 8, RouteAttempts: 1})
			p.Wait()
			var summary map[string]any
			for _, line := range strings.Split(output.String(), "\n") {
				if i := strings.Index(line, "SANDHI_OBSERVATION_STATUS "); i >= 0 {
					if err := json.Unmarshal([]byte(line[i+len("SANDHI_OBSERVATION_STATUS "):]), &summary); err != nil {
						t.Fatal(err)
					}
				}
			}
			if summary == nil {
				t.Fatalf("status log missing: %s", output.String())
			}
			for _, forbidden := range []string{key, wireB64, wireMAC, sensitiveMarker, "UNTRUSTED_REMOTE_LOOKALIKE"} {
				if forbidden != "" && strings.Contains(output.String(), forbidden) {
					t.Fatal("raw/auth-sensitive or untrusted data leaked")
				}
			}
			if tc.badMAC {
				if summary["state"] != "UNCONFIRMED" || summary["receipt_authentication"] != nil || summary["sandhi"] != nil {
					t.Fatal(summary)
				}
				return
			}
			auth, ok := summary["receipt_authentication"].(map[string]any)
			if !ok || auth["source_verified"] != true || auth["schema"] != "ccro.sandhi.source-receipt-auth@1.0.0" ||
				auth["receipt_b64_sha256"] != localHash([]byte(wireB64)) ||
				auth["consumer_proof_sha256"] != localHash([]byte(wireMAC)) ||
				auth["request_body_sha256"] != requestHash || auth["correlation_id"] != corrID || auth["event_id"] != eventID ||
				auth["offline_verification"] != "REQUIRES_ORIGINAL_ENVELOPE_AND_AUTHORIZED_KEY" {
				t.Fatal(summary)
			}
			fruit, ok := summary["sandhi"].(map[string]any)
			if !ok || fruit["snapshot_sha256_state"] != tc.state {
				t.Fatal(summary)
			}
			if tc.state == "AUTHENTICATED_RECEIPT_FIELD" {
				if fruit["snapshot_sha256"] != tc.snapshot {
					t.Fatal(summary)
				}
			} else if _, present := fruit["snapshot_sha256"]; present {
				t.Fatal("unverified or absent hash promoted", summary)
			}
		})
	}
}

func TestLearningSandhiIdentityRegistrationTelemetry(t *testing.T) {
	const key = "fixture-only-observation-key-0123456789"
	for _, mode := range []string{"valid", "missing", "invalid-hash", "wrong-fruit", "pending", "bad-mac"} {
		t.Run(mode, func(t *testing.T) {
			var logs bytes.Buffer
			prior := log.Writer()
			log.SetOutput(&logs)
			defer log.SetOutput(prior)
			cycle := strings.Repeat("1", 64)
			identity := strings.Repeat("c", 64)
			seed, _ := json.Marshal([]string{"n07", cycle})
			fid := "SANDHI-FRUIT:" + localHash(seed)
			p, err := NewLearningSandhiPublisher(func(ctx context.Context, target, cap string, req map[string]any, corr string) (map[string]any, error) {
				packet := req["packet"].(map[string]any)
				raw, _ := base64.StdEncoding.Strict().DecodeString(packet["body_b64"].(string))
				var body map[string]any
				_ = json.Unmarshal(raw, &body)
				fruit := map[string]any{"status": "SANDHI_COMMIT", "fruit_id": fid, "record_sha256": strings.Repeat("b", 64), "snapshot_sha256": strings.Repeat("a", 64), "identity_registration_status": "LOCAL_IDENTITY_REGISTERED", "identity_registration_sha256": identity, "local_record_complete": true, "owner_attested": true, "external_execution_verified": false, "canonical_promotion": false, "durability_state": "FILE_PERSISTED_NOT_RESTART_VERIFIED"}
				switch mode {
				case "missing":
					delete(fruit, "identity_registration_sha256")
				case "invalid-hash":
					fruit["identity_registration_sha256"] = "invalid"
				case "wrong-fruit":
					fruit["fruit_id"] = "SANDHI-FRUIT:" + strings.Repeat("d", 64)
				case "pending":
					fruit["identity_registration_status"] = "LAW_REGISTRATION_PENDING"
				}
				receipt := map[string]any{"origin": "N07", "target": "CCRO", "correlationId": corr, "eventId": body["eventId"], "state": "CONSUMED", "bodySha256": localHash(raw), "ccro_validation": true, "sandhi": fruit}
				out, _ := json.Marshal(receipt)
				b64 := base64.StdEncoding.EncodeToString(out)
				sig := originProof(key, "N07", "CCRO", "/receipt", Event, corr, b64)
				if mode == "bad-mac" {
					sig = strings.Repeat("0", 64)
				}
				return map[string]any{"payload": map[string]any{"receipt_b64": b64, "consumerProof": sig}}, nil
			}, key)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			p.Observe(learning.SandhiObservation{CycleID: cycle, CorrelationID: "native-fixture-corr", Operation: "neural.learn@1.0.0", InputHash: strings.Repeat("2", 64), ValidationHash: strings.Repeat("3", 64), EffectHash: strings.Repeat("4", 64), InputCount: 8, TargetCount: 8})
			p.Wait()
			var got map[string]any
			for _, line := range strings.Split(logs.String(), "\n") {
				if i := strings.Index(line, "SANDHI_OBSERVATION_STATUS "); i >= 0 {
					if err = json.Unmarshal([]byte(line[i+len("SANDHI_OBSERVATION_STATUS "):]), &got); err != nil {
						t.Fatal(err)
					}
				}
			}
			if got == nil {
				t.Fatal(logs.String())
			}
			if mode == "bad-mac" {
				if got["state"] != "UNCONFIRMED" || got["sandhi"] != nil {
					t.Fatal(got)
				}
				return
			}
			fruit := got["sandhi"].(map[string]any)
			if mode == "valid" {
				if fruit["identity_registration_sha256"] != identity || fruit["identity_registration_sha256_state"] != "AUTHENTICATED_RECEIPT_FIELD" || got["operation_correlation_id"] != "native-fixture-corr" {
					t.Fatal(got)
				}
			} else {
				if _, ok := fruit["identity_registration_sha256"]; ok {
					t.Fatal(got)
				}
				if fruit["identity_registration_sha256_state"] != "LACUNA" {
					t.Fatal(got)
				}
			}
		})
	}
}
