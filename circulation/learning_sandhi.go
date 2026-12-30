// Native owner observation adapter. No separate learning or persistence owner.
package circulation

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"regexp"
	"sync"
	"time"

	"github.com/divibisoul/Orquestrador-/learning"
)

type OwnerMeshCall func(context.Context, string, string, map[string]any, string) (map[string]any, error)

// LearningReceiptAuthentication is a local attestation of an executed
// verification, not a new signature or independently verifiable HMAC proof.
// Hashes commit to exact transport strings; no raw payload, MAC or key is exported.
type LearningReceiptAuthentication struct {
	Schema              string `json:"schema"`
	Scope               string `json:"scope"`
	Origin              string `json:"origin"`
	Target              string `json:"target"`
	Capability          string `json:"capability"`
	CorrelationID       string `json:"correlation_id"`
	EventID             string `json:"event_id"`
	BodySHA256          string `json:"request_body_sha256"`
	ReceiptB64SHA256    string `json:"receipt_b64_sha256"`
	ConsumerProofSHA256 string `json:"consumer_proof_sha256"`
	SourceVerified      bool   `json:"source_verified"`
	OfflineVerification string `json:"offline_verification"`
}

type LearningSandhiStatus struct {
	CycleID     string                         `json:"cycle_id"`
	State       string                         `json:"state"`
	Sandhi      map[string]any                 `json:"sandhi,omitempty"`
	ReceiptAuth *LearningReceiptAuthentication `json:"receipt_authentication,omitempty"`
}
type LearningSandhiPublisher struct {
	source   *Source
	ctx      context.Context
	cancel   context.CancelFunc
	mu       sync.Mutex
	statuses map[string]LearningSandhiStatus
	active   int
	closed   bool
	wg       sync.WaitGroup
}

var learningHex = regexp.MustCompile("^[a-f0-9]{64}$")
var learningRef = regexp.MustCompile("^[A-Za-z0-9_.:@-]{1,128}$")

func localHash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

// The caller supplies the existing configured N07 PeerClient (HMAC checked).
// SignOrigin independently authenticates the pair N07 -> CCRO.
func NewLearningSandhiPublisher(call OwnerMeshCall, key string) (*LearningSandhiPublisher, error) {
	if call == nil || len(key) < 32 {
		return nil, errors.New("SANDHI_N07_OWNER_ROUTE_UNCONFIGURED")
	}
	p := &LearningSandhiPublisher{statuses: make(map[string]LearningSandhiStatus)}
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.source = NewSource(func(ctx context.Context, cap string, body map[string]any) (map[string]any, error) {
		corr, ok := body["correlationId"].(string)
		if cap != Event || body["target"] != "CCRO" || !ok {
			return nil, errors.New("SANDHI_ROUTE_INVALID")
		}
		packet, e := SignOrigin("N07", "CCRO", cap, corr, body, key)
		if e != nil {
			return nil, e
		}
		envelope, e := call(ctx, "N01", "sara.origin.circulation@1.0.0", map[string]any{"capability": cap, "packet": packet}, corr)
		if e != nil {
			// Preserve bounded diagnostic classification; never forward raw request.
			if payload, ok := envelope["payload"].(map[string]any); ok {
				if code, ok := payload["error"].(string); ok && learningRef.MatchString(code) {
					log.Printf("N07_SANDHI_OWNER_ROUTE_ERROR %s", code)
				}
			}
			return nil, e
		}
		outer, ok := envelope["payload"].(map[string]any)
		if !ok {
			return nil, errors.New("SANDHI_RECEIPT_PAYLOAD_INVALID")
		}
		receipt, e := VerifyOwnerReceipt("N07", "CCRO", cap, corr, outer, key)
		if e != nil {
			return nil, e
		}
		b64, _ := packet["body_b64"].(string)
		raw, e := base64.StdEncoding.Strict().DecodeString(b64)
		if e != nil || receipt["bodySha256"] != localHash(raw) || receipt["state"] != "CONSUMED" || receipt["eventId"] != body["eventId"] || receipt["ccro_validation"] != true {
			return nil, errors.New("CCRO_OWNER_RECEIPT_INVALID")
		}
		// Only after VerifyOwnerReceipt and exact request correlation/content
		// checks succeeded. These strings already passed type validation.
		receiptB64 := outer["receipt_b64"].(string)
		consumerProof := outer["consumerProof"].(string)
		eventID, ok := body["eventId"].(string)
		if !ok || !learningRef.MatchString(eventID) {
			return nil, errors.New("CCRO_OWNER_RECEIPT_EVENT_ID_INVALID")
		}
		// Private local field overrides any untrusted lookalike in the
		// received JSON; it never modifies the authenticated wire bytes.
		receipt["_n07_local_receipt_authentication"] = &LearningReceiptAuthentication{
			Schema: "ccro.sandhi.source-receipt-auth@1.0.0",
			Scope:  "SOURCE_VERIFIED_HMAC_AND_REQUEST_IDENTITY",
			Origin: "N07", Target: "CCRO", Capability: cap,
			CorrelationID: corr, EventID: eventID, BodySHA256: localHash(raw),
			ReceiptB64SHA256:    localHash([]byte(receiptB64)),
			ConsumerProofSHA256: localHash([]byte(consumerProof)),
			SourceVerified:      true,
			OfflineVerification: "REQUIRES_ORIGINAL_ENVELOPE_AND_AUTHORIZED_KEY",
		}
		return receipt, nil
	})
	return p, nil
}

func (p *LearningSandhiPublisher) Observe(o learning.SandhiObservation) {
	if !learningHex.MatchString(o.CycleID) || !learningRef.MatchString(o.CorrelationID) || !learningRef.MatchString(o.Operation) ||
		!learningHex.MatchString(o.InputHash) || !learningHex.MatchString(o.ValidationHash) || !learningHex.MatchString(o.EffectHash) ||
		o.InputHash == o.ValidationHash || o.InputHash == o.EffectHash || o.ValidationHash == o.EffectHash {
		return
	}
	phase := func(name, state, hash string, measure map[string]any) map[string]any {
		return map[string]any{"phase": name, "outcome": "OBSERVED", "evidence": map[string]any{"artifact_sha256": hash, "scope": "N07_NATIVE_LEARNING_OWNER_LOCAL", "state": state, "measure": measure}}
	}
	data := map[string]any{"kind": "ccro.sandhi.observation@1.0.0", "cycle_id": o.CycleID, "next_cycle_id": localHash([]byte("next:" + o.CycleID)), "prior_fruit_id": nil,
		"operation": o.Operation, "operation_correlation_id": o.CorrelationID, "fruit_poles": map[string]any{"structuring": "native admitted learning experience", "manifesting": "existing learning owner applied local effect"},
		"phases": []any{phase("BEGINNING", "INPUT_RECEIVED", o.InputHash, map[string]any{"input_count": o.InputCount, "target_count": o.TargetCount}), phase("MIDDLE", "VALIDATED_AND_ROUTED", o.ValidationHash, map[string]any{"prefrontal_admitted": true, "replay_reserved": true}), phase("END", "EFFECT_APPLIED", o.EffectHash, map[string]any{"applied": true, "route_attempts": o.RouteAttempts, "route_weight": o.RouteWeight, "store_configured": o.StoreConfigured, "external_durability_verified": false})}}
	if o.TrainingActionSHA != "" || o.TrainingReviewSHA != "" {
		if !learningHex.MatchString(o.TrainingActionSHA) || !learningHex.MatchString(o.TrainingReviewSHA) {
			return
		}
		end := data["phases"].([]any)[2].(map[string]any)["evidence"].(map[string]any)["measure"].(map[string]any)
		end["training_action_sha256"] = o.TrainingActionSHA
		end["training_sara_review_sha256"] = o.TrainingReviewSHA
	}
	raw, e := json.Marshal(data)
	if e != nil || len(raw) > 4096 {
		return
	}
	p.mu.Lock()
	if _, exists := p.statuses[o.CycleID]; exists || p.closed || len(p.statuses) >= 4096 {
		p.mu.Unlock()
		return
	}
	if p.active >= 4 {
		p.statuses[o.CycleID] = LearningSandhiStatus{CycleID: o.CycleID, State: "CAPACITY"}
		p.mu.Unlock()
		return
	}
	p.statuses[o.CycleID] = LearningSandhiStatus{CycleID: o.CycleID, State: "PENDING"}
	p.active++
	p.wg.Add(1)
	p.mu.Unlock()
	go func() {
		defer p.wg.Done()
		ctx, cancel := context.WithTimeout(p.ctx, 8*time.Second)
		defer cancel()
		r, e := p.source.Publish(ctx, "CCRO", data)
		s := LearningSandhiStatus{CycleID: o.CycleID, State: "UNCONFIRMED"}
		if e != nil {
			log.Printf("N07_SANDHI_DELIVERY_UNCONFIRMED %v", e)
		}
		if e == nil {
			s.State = "TRANSPORT_ONLY"
			s.ReceiptAuth, _ = r["_n07_local_receipt_authentication"].(*LearningReceiptAuthentication)
			if fruit, ok := r["sandhi"].(map[string]any); ok {
				s.State = "SANDHI_RESULT_RECEIVED"
				s.Sandhi = fruit
			}
		}
		p.mu.Lock()
		p.statuses[o.CycleID] = s
		p.active--
		p.mu.Unlock()
		// Operational evidence: log only identifiers, status and selected owner
		// outcomes, never raw input or the owner authentication key.
		summary := map[string]any{"cycle_id": s.CycleID, "state": s.State, "operation_correlation_id": o.CorrelationID}
		if s.ReceiptAuth != nil {
			summary["receipt_authentication"] = s.ReceiptAuth
		}
		if s.Sandhi != nil {
			fields := map[string]any{"status": s.Sandhi["status"], "fruit_id": s.Sandhi["fruit_id"], "appended": s.Sandhi["appended"], "durability_state": s.Sandhi["durability_state"], "record_sha256": s.Sandhi["record_sha256"]}
			// This confirms presence and shape of an authenticated receipt
			// field, not an independent reconstruction of SARA's ledger.
			if hash, exists := s.Sandhi["snapshot_sha256"]; !exists {
				fields["snapshot_sha256_state"] = "NOT_EXPORTED_BY_RECEIPT"
			} else if value, ok := hash.(string); ok && learningHex.MatchString(value) && s.ReceiptAuth != nil && s.ReceiptAuth.SourceVerified {
				fields["snapshot_sha256"] = value
				fields["snapshot_sha256_state"] = "AUTHENTICATED_RECEIPT_FIELD"
			} else {
				fields["snapshot_sha256_state"] = "INVALID_OR_UNVERIFIED"
			}
			// The source verified the existing owner pair receipt; this is a
			// bounded reference to SARA's registration, not a second ledger.
			fields["identity_registration_sha256_state"] = "LACUNA"
			seed, _ := json.Marshal([]string{"n07", s.CycleID})
			identity, identityOK := s.Sandhi["identity_registration_sha256"].(string)
			recordHash, recordOK := s.Sandhi["record_sha256"].(string)
			snapshot, snapshotOK := s.Sandhi["snapshot_sha256"].(string)
			durability, durabilityOK := s.Sandhi["durability_state"].(string)
			if s.ReceiptAuth != nil && s.ReceiptAuth.SourceVerified &&
				s.Sandhi["status"] == "SANDHI_COMMIT" && s.Sandhi["local_record_complete"] == true &&
				s.Sandhi["owner_attested"] == true && s.Sandhi["external_execution_verified"] == false &&
				s.Sandhi["canonical_promotion"] == false &&
				s.Sandhi["fruit_id"] == "SANDHI-FRUIT:"+localHash(seed) &&
				s.Sandhi["identity_registration_status"] == "LOCAL_IDENTITY_REGISTERED" &&
				identityOK && learningHex.MatchString(identity) && recordOK && learningHex.MatchString(recordHash) &&
				snapshotOK && learningHex.MatchString(snapshot) && durabilityOK &&
				(durability == "FILE_PERSISTED_NOT_RESTART_VERIFIED" || durability == "PROCESS_LOCAL_NOT_DURABLE") {
				fields["identity_registration_sha256"] = identity
				fields["identity_registration_sha256_state"] = "AUTHENTICATED_RECEIPT_FIELD"
				fields["identity_registration_status"] = "LOCAL_IDENTITY_REGISTERED"
				fields["reference_scope"] = "SOURCE_VERIFIED_OWNER_RECEIPT_NOT_LEDGER_RECONSTRUCTION"
			}
			summary["sandhi"] = fields
		}
		if b, e := json.Marshal(summary); e == nil {
			log.Printf("SANDHI_OBSERVATION_STATUS %s", b)
		}
	}()
}
func (p *LearningSandhiPublisher) Statuses() []LearningSandhiStatus {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]LearningSandhiStatus, 0, len(p.statuses))
	for _, s := range p.statuses {
		raw, _ := json.Marshal(s)
		var clone LearningSandhiStatus
		_ = json.Unmarshal(raw, &clone)
		out = append(out, clone)
	}
	return out
}
func (p *LearningSandhiPublisher) Wait() { p.wg.Wait() }
func (p *LearningSandhiPublisher) Close() {
	p.mu.Lock()
	p.closed = true
	p.mu.Unlock()
	p.cancel()
	p.source.Close()
	p.Wait()
}
