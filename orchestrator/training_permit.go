package orchestrator

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"io"
	"math"
	"net"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

const TrainingPermitOperation = "neural.training.permit@1.0.0"

// Independent, explicit fixture configurations; no fallback between releases.
const historicalTrainingPin = "1970edd66bace521fd2124730ea642ad53af5b5b"
const trainingPin = "cb07e57e14d0b6d9bfda76025a8c4284bfb3fe57"

func knownTrainingPin(pin string) bool { return pin == trainingPin || pin == historicalTrainingPin }

var trainingRef = regexp.MustCompile("^[A-Za-z0-9_.:@-]{1,128}$")
var trainingHex = regexp.MustCompile("^[a-f0-9]{64}$")

type TrainingAction struct {
	Schema        string `json:"schema"`
	Origin        string `json:"origin"`
	Target        string `json:"target"`
	Operation     string `json:"operation"`
	CorrelationID string `json:"correlation_id"`
	Purpose       string `json:"purpose"`
	VectorSHA     string `json:"vector_sha256"`
	Dimension     int    `json:"dimension"`
	ModelSHA      string `json:"model_sha256"`
	MatrixSHA     string `json:"matrix_sha256"`
	CCROPin       string `json:"ccro_pin"`
}

func (a TrainingAction) valid(pin string) bool {
	return a.Schema == "soul.training.action/1" && a.Origin == "N06" && a.Target == "N07" && a.Operation == "neural.learn@1.0.0" && knownTrainingPin(pin) && a.CCROPin == pin && a.Dimension >= 1 && a.Dimension <= 4096 && trainingRef.MatchString(a.CorrelationID) && trainingRef.MatchString(a.Purpose) && trainingHex.MatchString(a.VectorSHA) && trainingHex.MatchString(a.ModelSHA) && trainingHex.MatchString(a.MatrixSHA)
}
func (a TrainingAction) SHA() string {
	s := strings.Join([]string{a.Schema, a.Origin, a.Target, a.Operation, a.CorrelationID, a.Purpose, a.VectorSHA, fmt.Sprint(a.Dimension), a.ModelSHA, a.MatrixSHA, a.CCROPin}, "\n")
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
func TrainingVectorSHA(values []float64) (string, error) {
	if len(values) == 0 || len(values)%2 != 0 || len(values) > 8192 {
		return "", errors.New("TRAINING_VECTOR_BOUND")
	}
	h := sha256.New()
	h.Write([]byte("soul.training.vector/1\x00"))
	var b [8]byte
	binary.BigEndian.PutUint32(b[:4], uint32(len(values)/2))
	h.Write(b[:4])
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return "", errors.New("TRAINING_VECTOR_FINITE")
		}
		if v == 0 {
			v = 0
		}
		binary.BigEndian.PutUint64(b[:], math.Float64bits(v))
		h.Write(b[:])
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func trainingMAC(key string, parts ...string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte(strings.Join(parts, "\n")))
	return hex.EncodeToString(m.Sum(nil))
}
func trainingMatch(key, got string, parts ...string) bool {
	return trainingHex.MatchString(got) && hmac.Equal([]byte(got), []byte(trainingMAC(key, parts...)))
}
func strictTrainingJSON(raw string, out any) error {
	if len(raw) == 0 || len(raw) > 4096 {
		return errors.New("TRAINING_JSON_BOUND")
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if err := d.Decode(out); err != nil {
		return err
	}
	if d.Decode(new(any)) != io.EOF {
		return errors.New("TRAINING_JSON_TRAILING")
	}
	return nil
}

type trainingPolicy struct {
	PolicyID   string         `json:"policy_id"`
	Action     TrainingAction `json:"action"`
	ExpiresAt  int64          `json:"expires_at_ms"`
	MaxEffects int            `json:"max_effects"`
	Cost       *float64       `json:"cost"`
	Risk       *float64       `json:"risk"`
	Utility    *float64       `json:"utility"`
}
type trainingRequest struct {
	Action TrainingAction `json:"action"`
	Proof  string         `json:"proof"`
}
type TrainingReview func(context.Context, TrainingAction) (map[string]any, error)
type TrainingPermitService struct {
	mu        sync.Mutex
	policy    trainingPolicy
	cortex    *prefrontal.Cortex
	reviewer  TrainingReview
	key       string
	state     string
	token     string
	expires   int64
	reviewSHA string
	now       func() time.Time
}
type TrainingPermit struct {
	Schema     string         `json:"schema"`
	Status     string         `json:"status"`
	Action     TrainingAction `json:"action"`
	ActionSHA  string         `json:"action_sha256"`
	Token      string         `json:"token"`
	ExpiresAt  int64          `json:"expires_at_ms"`
	ReviewSHA  string         `json:"sara_review_sha256"`
	DecisionID string         `json:"n07_decision_id"`
	Proof      string         `json:"proof"`
	MaxEffects int            `json:"max_effects"`
}

func newTrainingPermit(c *prefrontal.Cortex, review TrainingReview, key, raw, selectedPin string) (*TrainingPermitService, error) {
	var p trainingPolicy
	if strictTrainingJSON(raw, &p) != nil || !p.Action.valid(selectedPin) || !trainingRef.MatchString(p.PolicyID) || p.MaxEffects != 1 || p.Cost == nil || p.Risk == nil || p.Utility == nil || len(key) < 32 || review == nil || c == nil {
		return nil, errors.New("TRAINING_POLICY_INVALID")
	}
	for _, v := range []float64{*p.Cost, *p.Risk, *p.Utility} {
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
			return nil, errors.New("TRAINING_POLICY_SCORE_INVALID")
		}
	}
	return &TrainingPermitService{policy: p, cortex: c, reviewer: review, key: key, now: time.Now}, nil
}
func (s *TrainingPermitService) Issue(ctx context.Context, source, corr, raw string) (TrainingPermit, error) {
	var q trainingRequest
	var empty TrainingPermit
	if strictTrainingJSON(raw, &q) != nil || source != "N06" || corr != q.Action.CorrelationID || q.Action != s.policy.Action || !trainingMatch(s.key, q.Proof, "issue", q.Action.SHA()) {
		return empty, errors.New("TRAINING_REQUEST_UNAUTHORIZED")
	}
	a := q.Action
	sha := a.SHA()
	now := s.now().UnixMilli()
	s.mu.Lock()
	if s.state != "" || now >= s.policy.ExpiresAt || s.policy.ExpiresAt > now+300000 {
		s.mu.Unlock()
		return empty, errors.New("TRAINING_POLICY_RESERVED_OR_EXPIRED")
	}
	s.state = "pending"
	s.mu.Unlock()
	// Operator-provided scores, not scores from the caller. Independent SARA
	// policy is also required before committing this local prefrontal decision.
	cand := prefrontal.Candidate{ID: sha, Cost: *s.policy.Cost, Risk: *s.policy.Risk, Utility: *s.policy.Utility, Context: map[string]any{"capability": a.Operation, "purpose": a.Purpose, "action_sha256": sha}}
	if err := s.cortex.ValidateAction(cand); err != nil {
		return empty, errors.New("TRAINING_PREFRONTAL_DENIED")
	}
	r, err := s.reviewer(ctx, a)
	if err != nil {
		return empty, errors.New("TRAINING_SARA_UNCONFIRMED")
	}
	reviewSHA, ok := r["review_sha256"].(string)
	expires, ok2 := r["expires_at_ms"].(float64)
	issued, ok3 := r["issued_at_ms"].(float64)
	var remote TrainingAction
	rawAction, _ := json.Marshal(r["action"])
	signed := map[string]any{}
	for k, v := range r {
		if k != "review_sha256" {
			signed[k] = v
		}
	}
	canonical, _ := json.Marshal(signed)
	check := sha256.Sum256(canonical)
	now = s.now().UnixMilli()
	if !ok || !ok2 || !ok3 || !trainingHex.MatchString(reviewSHA) || hex.EncodeToString(check[:]) != reviewSHA || strictTrainingJSON(string(rawAction), &remote) != nil || remote != a || r["schema"] != "ccro.training.permit.review/1" || r["status"] != "AUTHORIZED_LOCAL_FIXTURE_POLICY" || r["scope"] != "EXPLICIT_OPERATOR_DECLARED_DISPOSABLE_POLICY_ONLY" || r["action_authorized"] != true || r["action_sha256"] != sha || r["max_effects"] != float64(1) || r["state_mutated"] != false || r["inherited"] != false || expires != math.Trunc(expires) || issued != math.Trunc(issued) || int64(issued) > now+1000 || int64(expires) <= now || int64(expires) > now+15000 || int64(expires) > s.policy.ExpiresAt {
		return empty, errors.New("TRAINING_SARA_DENIED_OR_INVALID")
	}
	d, err := s.cortex.Commit(cand, "explicit disposable action policy and independent SARA review "+reviewSHA)
	if err != nil || !d.Committed {
		return empty, errors.New("TRAINING_PREFRONTAL_DENIED")
	}
	var tokenBytes [32]byte
	if _, err = rand.Read(tokenBytes[:]); err != nil {
		return empty, errors.New("TRAINING_TOKEN_UNAVAILABLE")
	}
	token := hex.EncodeToString(tokenBytes[:])
	s.mu.Lock()
	defer s.mu.Unlock()
	s.token = token
	s.expires = int64(expires)
	s.reviewSHA = reviewSHA
	s.state = "issued"
	out := TrainingPermit{"soul.training.permit/1", "AUTHORIZED_LOCAL_FIXTURE_POLICY", a, sha, token, s.expires, reviewSHA, d.ID, "", 1}
	out.Proof = trainingMAC(s.key, "permit", sha, token, fmt.Sprint(s.expires), reviewSHA)
	return out, nil
}
func (s *TrainingPermitService) Consume(message protocol.Message) error {
	a := s.policy.Action
	sha := a.SHA()
	vector, err := TrainingVectorSHA(message.Payload)
	token := message.Metadata["training_permit_token"]
	proof := message.Metadata["training_permit_proof"]
	if err != nil || message.Source != "N06" || message.Target != "N07" || message.CorrelationID != a.CorrelationID || message.TraceID != a.CorrelationID || message.Metadata["training_purpose"] != a.Purpose || len(message.Payload) != 2*a.Dimension || vector != a.VectorSHA || !trainingMatch(s.key, proof, "consume", sha, token) {
		return errors.New("TRAINING_ACTION_MISMATCH")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state != "issued" || s.now().UnixMilli() >= s.expires || !hmac.Equal([]byte(token), []byte(s.token)) {
		return errors.New("TRAINING_PERMIT_EXPIRED_OR_CONSUMED")
	}
	// Never release on downstream error; native outcome may be ambiguous.
	s.state = "consumed"
	s.token = ""
	return nil
}
func RegisterTrainingPermit(e *Engine, reviewer TrainingReview, eligible bool) error {
	raw := os.Getenv("SOUL_N07_TRAINING_POLICY_JSON")
	if raw == "" {
		return nil
	}
	host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
	key := os.Getenv("SOUL_CIRCULATION_N06_N07_KEY")
	mesh := os.Getenv("SOUL_MESH_HMAC_SECRET")
	sara := os.Getenv("SOUL_CIRCULATION_N07_CCRO_KEY")
	if !eligible || os.Getenv("SOUL_TRAINING_PERMIT_FIXTURE_ONLY") != "true" || host != "127.0.0.1" || len(mesh) < 32 || len(sara) < 32 || key == mesh || key == sara || key == os.Getenv("SOUL_MESH_TOKEN") {
		return errors.New("TRAINING_REQUIRES_EXPLICIT_ISOLATED_POLICY")
	}
	s, err := newTrainingPermit(e.cortex, reviewer, key, raw, os.Getenv("SOUL_TRAINING_CCRO_PIN"))
	if err != nil {
		return err
	}
	e.trainingPermit = s
	return e.Register(TrainingPermitOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		p, err := s.Issue(ctx, m.Source, m.CorrelationID, m.Metadata["training_permit_json"])
		if err != nil {
			return protocol.Result{}, err
		}
		b, _ := json.Marshal(p)
		return protocol.Result{Metadata: map[string]string{"training_permit": string(b)}}, nil
	})
}
