package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net"
	"os"
	"regexp"
	"sync"
	"time"

	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
)

const MatrixRoleProofOperation = "ccro.matrix.six-role.proof@1.0.0"
const matrixProofPin = "924ddef2bf7c1db00ec99047aec022a4c3eec0ac"
const matrixNestedSHA = "8a4938a24cd3d2b16fe456726a99ee8b94c4f076cdd67713ef2dfbee0950abe6"

var matrixProofCorr = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,128}$`)
var matrixRoles = []string{"BRAHMA", "SARASWATI", "VISHNU", "LAKSHMI", "SHIVA", "SHAKTI"}
var matrixPairs = []string{"BRAHMA_SARASWATI", "VISHNU_LAKSHMI", "SHIVA_SHAKTI"}
var matrixRoleOps = []string{"native.operation.inventory", "sara.ccro.validate@1.0.0", "sara.ccro.describe@1.0.0+neural.parameters@1.0.0", "native.learning.budget", "native.prefrontal.admission", "neural.learn@1.0.0+neural.parameters@1.0.0"}
var matrixPhases = []string{"BEGINNING", "MIDDLE", "END"}

type MatrixProofCCROOwner interface {
	CCROValidate(context.Context, string) (map[string]any, error)
	CCRODescribe(context.Context, string) (map[string]any, error)
}
type matrixProofStep struct {
	Role      string         `json:"role"`
	Identity  string         `json:"identity"`
	Pair      string         `json:"pair"`
	Phase     string         `json:"phase"`
	Operation string         `json:"operation"`
	Scope     string         `json:"scope"`
	FPLR      []string       `json:"fplr"`
	Input     string         `json:"input_sha256"`
	Previous  string         `json:"previous_receipt_sha256"`
	Output    map[string]any `json:"output"`
	OutputSHA string         `json:"output_sha256"`
	Hash      string         `json:"receipt_sha256"`
}
type matrixProofPair struct {
	Pair    string `json:"pair"`
	Forward string `json:"forward_sha256"`
	Return  string `json:"return_sha256"`
	Scope   string `json:"scope"`
	Hash    string `json:"receipt_sha256"`
}
type matrixProofCross struct {
	From           string `json:"from"`
	To             string `json:"to"`
	Forward        string `json:"forward_sha256"`
	Return         string `json:"return_sha256"`
	ConsumingBegin string `json:"consuming_begin_sha256"`
	Scope          string `json:"scope"`
	Hash           string `json:"receipt_sha256"`
}
type matrixProofReceipt struct {
	State                  string             `json:"state"`
	Scope                  string             `json:"scope"`
	Origin                 string             `json:"origin"`
	Instance               string             `json:"matrix_instance_id"`
	Cycle                  string             `json:"cycle_id"`
	RequestSHA             string             `json:"request_sha256"`
	Steps                  []matrixProofStep  `json:"steps"`
	Pairs                  []matrixProofPair  `json:"pairs"`
	Cross                  []matrixProofCross `json:"cross"`
	NextSeed               string             `json:"next_seed_candidate_sha256,omitempty"`
	NativeEffect           string             `json:"native_learning_state"`
	Complete               bool               `json:"local_roles_complete"`
	CanonicalFruitVerified bool               `json:"canonical_fruit_verified"`
	RuntimeNetworkObserved bool               `json:"all_role_links_transport_observed"`
}
type matrixProofAdmission struct{ digest, status string }
type matrixProofService struct {
	e      *Engine
	owner  MatrixProofCCROOwner
	mu     sync.Mutex
	active bool
	seen   map[string]matrixProofAdmission
}

func matrixProofHash(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func matrixProofFPLR(i int) []string {
	n := []string{"1", "2", "3"}[i/2]
	return []string{"F" + n + ".E", "F" + n + ".M", "P" + n + ".1", "P" + n + ".2", "P" + n + ".3", "L" + n + ".1", "L" + n + ".2", "L" + n + ".3", "R" + n + ".1", "R" + n + ".2", "R" + n + ".3", "SANDHI-NETWORK:R3", "SANDHI-NETWORK:R4", "SANDHI-NETWORK:R5", "SANDHI-NETWORK:R7"}
}
func matrixProofStepValid(v matrixProofStep) bool {
	h := v.Hash
	v.Hash = ""
	return profileHex64.MatchString(h) && v.OutputSHA == matrixProofHash(v.Output) && h == matrixProofHash(v)
}
func matrixProofPairValid(v matrixProofPair) bool {
	h := v.Hash
	v.Hash = ""
	return profileHex64.MatchString(h) && h == matrixProofHash(v)
}
func (r *matrixProofReceipt) step(i int, phase, op, input string, output map[string]any) (matrixProofStep, error) {
	count := len(r.Steps)
	offset := count % 3
	if i < 0 || i >= len(matrixRoles) || count >= 18 || i != count/3 || phase != matrixPhases[offset] || !profileHex64.MatchString(input) {
		return matrixProofStep{}, errors.New("MATRIX_ROLE_STEP_BOUND")
	}
	previous := ""
	if count == 0 {
		if i != 0 || phase != "BEGINNING" || input != r.RequestSHA {
			return matrixProofStep{}, errors.New("MATRIX_ROOT_INPUT_MISMATCH")
		}
	} else {
		last := r.Steps[count-1]
		previous = last.Hash
		if !matrixProofStepValid(last) {
			return matrixProofStep{}, errors.New("MATRIX_PRIOR_INVALID")
		}
		if phase != "BEGINNING" || i%2 == 1 {
			if input != last.Hash {
				return matrixProofStep{}, errors.New("MATRIX_PREDECESSOR_MISMATCH")
			}
		} else {
			if len(r.Pairs) != i/2 {
				return matrixProofStep{}, errors.New("MATRIX_PAIR_MISSING")
			}
			p := r.Pairs[len(r.Pairs)-1]
			if !matrixProofPairValid(p) || input != p.Hash || p.Return != last.Hash {
				return matrixProofStep{}, errors.New("MATRIX_PAIR_HANDOFF_INVALID")
			}
		}
		if phase != "BEGINNING" && (last.Role != r.Instance+"/"+matrixRoles[i] || last.Phase != matrixPhases[offset-1]) {
			return matrixProofStep{}, errors.New("MATRIX_ROLE_PHASE_ORDER")
		}
	}
	v := matrixProofStep{Role: r.Instance + "/" + matrixRoles[i], Identity: matrixRoles[i], Pair: r.Instance + "/PAIR/" + matrixPairs[i/2], Phase: phase, Operation: op, Scope: "LOCAL_LOGICAL_ROLE_EVIDENCE", FPLR: matrixProofFPLR(i), Input: input, Previous: previous, Output: output, OutputSHA: matrixProofHash(output)}
	v.Hash = matrixProofHash(v)
	if !matrixProofStepValid(v) {
		return matrixProofStep{}, errors.New("MATRIX_ROLE_STEP_INTEGRITY")
	}
	r.Steps = append(r.Steps, v)
	return v, nil
}
func (r *matrixProofReceipt) pair(i int) (matrixProofPair, error) {
	if i < 1 || i >= len(matrixRoles) || i%2 == 0 || len(r.Steps) != (i+1)*3 || len(r.Pairs) != i/2 {
		return matrixProofPair{}, errors.New("MATRIX_PAIR_ORDER")
	}
	a, b0, b := r.Steps[i*3-1], r.Steps[i*3], r.Steps[i*3+2]
	if !matrixProofStepValid(a) || !matrixProofStepValid(b0) || !matrixProofStepValid(b) || a.Pair != b.Pair || b0.Input != a.Hash || b0.Previous != a.Hash {
		return matrixProofPair{}, errors.New("MATRIX_ROLE_PAIR_INTEGRITY")
	}
	v := matrixProofPair{Pair: a.Pair, Forward: a.Hash, Return: b.Hash, Scope: "LOCAL_RECIPROCAL_RECEIPT_VERIFIED_NOT_TRANSPORT"}
	v.Hash = matrixProofHash(v)
	if len(r.Pairs) > 0 {
		old := r.Pairs[len(r.Pairs)-1]
		first := r.Steps[(i-1)*3]
		if !matrixProofPairValid(old) || !matrixProofStepValid(first) || first.Input != old.Hash || first.Previous != old.Return {
			return matrixProofPair{}, errors.New("MATRIX_CROSS_PAIR_PREDECESSOR")
		}
		x := matrixProofCross{From: old.Pair, To: v.Pair, Forward: old.Hash, Return: v.Hash, ConsumingBegin: first.Hash, Scope: "LOCAL_CROSS_PAIR_RETURN_NOT_TRANSPORT"}
		x.Hash = matrixProofHash(x)
		r.Cross = append(r.Cross, x)
	}
	r.Pairs = append(r.Pairs, v)
	return v, nil
}
func matrixOwnerGate(v map[string]any, corr string) (string, bool) {
	x, _ := v["result"].(map[string]any)
	m, _ := x["matrix"].(map[string]any)
	n, _ := m["nested_foundations"].(map[string]any)
	runtime, _ := m["nested_runtime"].(map[string]any)
	constitution, _ := m["sandhi_network"].(map[string]any)
	model, _ := m["model_hash_sha256"].(string)
	return model, v["operation"] == "sara.ccro.validate" && v["correlation_id"] == corr && x["valid"] == true && x["status"] == "PASS" && x["state_mutated"] == false && x["dependency_pin_valid"] == true && x["package_record_valid"] == true && x["trace_integrity"] == true && x["provenance_integrity"] == true && profileHex64.MatchString(model) && m["valid"] == true && m["position_count"] == float64(27) && n["sha256"] == matrixNestedSHA && n["valid"] == true && n["identity_count"] == float64(6) && n["pair_count"] == float64(3) && runtime["valid"] == true && runtime["fixture"] == true && runtime["raw_state_preserved"] == true && runtime["traversal_complete"] == true && runtime["semantic_execution"] == false && runtime["runtime_network_observed"] == false && constitution["valid"] == true && constitution["new_count"] == float64(24) && constitution["prior_count"] == float64(33) && constitution["scope"] == "STRUCTURAL_ONLY"
}
func (s *matrixProofService) parameters(ctx context.Context, corr string) (uint64, string, error) {
	result, err := s.e.Execute(ctx, "neural.parameters@1.0.0", nil, map[string]string{"trace_id": corr, "correlation_id": corr})
	if err != nil || result.Status != "ok" {
		return 0, "", errors.New("MATRIX_NATIVE_PARAMETER_READ_FAILED")
	}
	var p struct {
		Size  *int    `json:"size"`
		Steps *uint64 `json:"learning_steps"`
	}
	raw := result.Metadata["parameters"]
	if json.Unmarshal([]byte(raw), &p) != nil || p.Size == nil || *p.Size != 8 || p.Steps == nil {
		return 0, "", errors.New("MATRIX_NATIVE_PARAMETER_SHAPE")
	}
	return *p.Steps, matrixProofHash(raw), nil
}
func (s *matrixProofService) run(ctx context.Context, m protocol.Message, digest string) (r matrixProofReceipt, err error) {
	r = matrixProofReceipt{State: "BLOCKED", Scope: "DISPOSABLE_LOCAL_DETERMINISTIC_ROLES_NOT_LLM_OR_CANONICAL_AGENT_NETWORK", Origin: m.Source, Cycle: matrixProofHash([]string{m.Source, m.CorrelationID, digest}), RequestSHA: digest, NativeEffect: "NOT_EXECUTED", Steps: []matrixProofStep{}, Pairs: []matrixProofPair{}, Cross: []matrixProofCross{}}
	r.Instance = "n07-role-" + r.Cycle[:24]
	s.e.mu.RLock()
	machine := s.e.learning
	s.e.mu.RUnlock()
	if machine == nil || s.owner == nil {
		return r, errors.New("MATRIX_OWNER_UNAVAILABLE")
	}
	var modelSHA string
	next := digest
	learnCorr := matrixProofHash([]string{r.Cycle, "SHAKTI", "native.learn"})
	for i := range matrixRoles {
		if ctx.Err() != nil {
			return r, ctx.Err()
		}
		corr := matrixProofHash([]string{r.Cycle, matrixRoles[i], "owner"})
		begin, er := r.step(i, "BEGINNING", "validate_handoff", next, map[string]any{"accepted_input_sha256": next, "identity": matrixRoles[i]})
		if er != nil {
			return r, er
		}
		var out map[string]any
		switch i {
		case 0:
			ops := s.e.Operations()
			present := map[string]bool{}
			for _, op := range ops {
				present[op] = true
			}
			if !present["neural.parameters@1.0.0"] || !present["neural.learn@1.0.0"] {
				return r, errors.New("MATRIX_NATIVE_CAPABILITY_UNAVAILABLE")
			}
			out = map[string]any{"owner": "N07", "native_registry_sha256": matrixProofHash(ops), "proposed_operation": "neural.learn@1.0.0"}
		case 1:
			gate, e := s.owner.CCROValidate(ctx, corr)
			var ok bool
			modelSHA, ok = matrixOwnerGate(gate, corr)
			if e != nil || !ok {
				return r, errors.New("MATRIX_CCRO_PROVENANCE_REJECTED")
			}
			out = map[string]any{"owner": "SARA", "canonical_pin": matrixProofPin, "matrix_model_sha256": modelSHA, "owner_response_sha256": matrixProofHash(gate), "owner_correlation": corr, "structural_only": true}
		case 2:
			desc, e := s.owner.CCRODescribe(ctx, corr)
			dm, _ := desc["matrix"].(map[string]any)
			s0 := machine.Snapshot()
			steps, sha, e2 := s.parameters(ctx, matrixProofHash([]string{corr, "baseline"}))
			if e != nil || e2 != nil || desc["available"] != true || desc["expected_commit"] != matrixProofPin || desc["dependency_pin_valid"] != true || desc["package_record_valid"] != true || dm["model_hash_sha256"] != modelSHA || steps != 0 || s0.Experiences != 0 || s0.Supervised != 0 || s0.PersistFailures != 0 {
				return r, errors.New("MATRIX_FIXTURE_BASELINE_OR_CONTINUITY_REJECTED")
			}
			out = map[string]any{"owner": "SARA+N07", "description_sha256": matrixProofHash(desc), "native_parameters_sha256": sha, "learning_steps": steps, "supervised": s0.Supervised, "experiences": s0.Experiences}
		case 3:
			deadline, ok := ctx.Deadline()
			snap := machine.Snapshot()
			if !ok || time.Until(deadline) < 2*time.Second || snap.Supervised != 0 || snap.Experiences != 0 {
				return r, errors.New("MATRIX_FIXTURE_BUDGET_REJECTED")
			}
			out = map[string]any{"max_native_mutations": 1, "vector_length": 16, "paid_provider_calls": 0, "remaining_ms": time.Until(deadline).Milliseconds(), "owner": "N07", "route_snapshot_count": len(snap.Routes)}
		case 4:
			if e := s.e.cortex.ValidateAction(prefrontal.Candidate{ID: learnCorr, Utility: 1, Context: map[string]any{"capability": "neural.learn@1.0.0", "learning": true, "event_type": "supervised"}}); e != nil {
				return r, errors.New("MATRIX_NATIVE_ADMISSION_REJECTED")
			}
			out = map[string]any{"owner": "N07.prefrontal", "admitted": true, "native_effect_id": learnCorr, "effect_not_executed": true}
		case 5:
			before := machine.Snapshot()
			if before.Supervised != 0 || before.Experiences != 0 {
				return r, errors.New("MATRIX_FIXTURE_CONCURRENT_EFFECT")
			}
			r.State = "UNCONFIRMED"
			r.NativeEffect = "UNCONFIRMED"
			result, e := s.e.Execute(ctx, "neural.learn@1.0.0", make([]float64, 16), map[string]string{"trace_id": learnCorr, "correlation_id": learnCorr, "matrix_origin": m.Source, "matrix_instance_id": r.Instance})
			if e != nil || result.Status != "ok" || result.Metadata["learning_state"] != "APPLIED" {
				return r, errors.New("MATRIX_NATIVE_LEARNING_UNCONFIRMED")
			}
			r.NativeEffect = "APPLIED"
			steps, sha, e := s.parameters(ctx, matrixProofHash([]string{corr, "readback"}))
			after := machine.Snapshot()
			if e != nil || steps != 1 || after.Supervised != 1 || after.Experiences != 1 || after.PersistFailures != 0 {
				return r, errors.New("MATRIX_NATIVE_EFFECT_READBACK_UNCONFIRMED")
			}
			out = map[string]any{"owner": "N07.learning", "actual_state": "APPLIED", "effect_correlation": learnCorr, "readback_sha256": sha, "learning_steps": steps, "supervised": after.Supervised, "experiences": after.Experiences, "sandhi_owner_receipt_pending": true}
		}
		middle, e := r.step(i, "MIDDLE", matrixRoleOps[i], begin.Hash, out)
		if e != nil {
			return r, e
		}
		if !matrixProofStepValid(middle) {
			return r, errors.New("MATRIX_ROLE_EVIDENCE_INVALID")
		}
		end, e := r.step(i, "END", "verify_and_return_role_receipt", middle.Hash, map[string]any{"verified_owner_receipt_sha256": middle.Hash, "role": matrixRoles[i]})
		if e != nil {
			return r, e
		}
		next = end.Hash
		if i%2 == 1 {
			pair, e := r.pair(i)
			if e != nil {
				return r, e
			}
			next = pair.Hash
		}
	}
	if len(r.Steps) != 18 || len(r.Pairs) != 3 || len(r.Cross) != 2 {
		return r, errors.New("MATRIX_ROLE_PROOF_INCOMPLETE")
	}
	r.NextSeed = matrixProofHash([]string{r.Cycle, r.Steps[0].Hash, r.Pairs[2].Hash, "PROPOSED_NEXT_CYCLE_NO_EXECUTION"})
	r.State = "LOCAL_ROLE_PROOF_COMPLETE"
	r.Complete = true
	return r, nil
}
func matrixProofReply(m protocol.Message, r any, err error) (protocol.Result, error) {
	raw, e := json.Marshal(r)
	if e != nil || len(raw) > 32768 {
		return protocol.Result{}, errors.New("MATRIX_PROOF_OUTPUT_BOUND")
	}
	out := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.matrix-role-proof", Target: m.Source, Status: "ok", Metadata: map[string]string{"matrix_role_proof_json": string(raw)}}
	if err != nil {
		out.Status = "error"
		out.Error = err.Error()
	}
	return out, err
}
func (s *matrixProofService) handle(ctx context.Context, m protocol.Message) (protocol.Result, error) {
	var req struct {
		Mode  string `json:"mode"`
		Allow bool   `json:"allow_fixture_learning"`
	}
	raw := m.Metadata["matrix_role_proof_json"]
	if m.Source != "N01" || m.Target != "N07" || !matrixProofCorr.MatchString(m.CorrelationID) || len(raw) > 1024 || decodeProfile(raw, &req) != nil || req.Mode != "bounded-learning-fixture" || !req.Allow {
		return matrixProofReply(m, map[string]any{"state": "REJECTED"}, errors.New("MATRIX_FIXTURE_INPUT_OR_AUTHORITY"))
	}
	key := m.Source + "\x00" + m.CorrelationID
	digest := matrixProofHash(req)
	s.mu.Lock()
	if old, ok := s.seen[key]; ok {
		s.mu.Unlock()
		if old.digest == digest && old.status == "LOCAL_ROLE_PROOF_COMPLETE" {
			return matrixProofReply(m, map[string]any{"state": "REPLAY_NO_EFFECT", "native_effect_repeated": false}, nil)
		}
		return matrixProofReply(m, map[string]any{"state": "UNCONFIRMED"}, errors.New("MATRIX_FIXTURE_IDENTITY_RESERVED"))
	}
	if s.active || len(s.seen) >= 64 {
		s.mu.Unlock()
		return matrixProofReply(m, map[string]any{"state": "BLOCKED"}, errors.New("MATRIX_FIXTURE_CAPACITY"))
	}
	s.active = true
	s.seen[key] = matrixProofAdmission{digest, "PENDING"}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.active = false
		if current := s.seen[key]; current.status == "PENDING" {
			s.seen[key] = matrixProofAdmission{digest, "UNCONFIRMED"}
		}
	}()
	r, err := s.run(ctx, m, digest)
	s.mu.Lock()
	s.seen[key] = matrixProofAdmission{digest, r.State}
	s.mu.Unlock()
	return matrixProofReply(m, r, err)
}
func RegisterMatrixRoleProof(e *Engine, owner MatrixProofCCROOwner, fixtureEligibility bool) error {
	if os.Getenv("N07_MATRIX_ROLE_PROOF_ENABLED") != "true" {
		return nil
	}
	host, _, err := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
	meshKey := os.Getenv("SOUL_MESH_HMAC_SECRET")
	pairKey := os.Getenv("SOUL_CIRCULATION_N07_CCRO_KEY")
	if err != nil || host != "127.0.0.1" || len(meshKey) < 32 || len(pairKey) < 32 || pairKey == meshKey || os.Getenv("SOUL_SANDHI_OBSERVATION_ENABLED") != "true" || os.Getenv("N07_MATRIX_ROLE_PROOF_FIXTURE_ONLY") != "true" || !fixtureEligibility || e == nil || owner == nil {
		return errors.New("MATRIX_FIXTURE_CONFIG_REQUIRED")
	}
	for _, k := range []string{"SOUL_MESH_TOKEN", "SARA_SERVICE_TOKEN", "N07_APP_TOKEN", "SOUL_N01_CIRCULATION_KEY"} {
		if pairKey == os.Getenv(k) {
			return errors.New("MATRIX_FIXTURE_DISTINCT_PAIR_REQUIRED")
		}
	}
	s := &matrixProofService{e: e, owner: owner, seen: map[string]matrixProofAdmission{}}
	return e.Register(MatrixRoleProofOperation, s.handle)
}
