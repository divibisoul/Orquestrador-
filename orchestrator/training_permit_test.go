package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/learning"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestN06RawLearnWithoutPermitRejected(t *testing.T) {
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	e, err := New(n, c, supergpu.New(nil))
	if err != nil {
		t.Fatal(err)
	}
	m, _ := learning.New(n, c, nil)
	if err := RegisterLearningOperations(e, m, n); err != nil {
		t.Fatal(err)
	}
	msg := protocol.NewMessage("N06", "N07", "command", "neural.learn@1.0.0", make([]float64, 16))
	msg.TraceID = "fresh-fixture-raw-no-permit"
	msg.CorrelationID = msg.TraceID
	if _, err = e.Submit(context.Background(), msg); err == nil {
		t.Fatal("N06 learning without action-bound permit")
	}
	if n.Parameters()["learning_steps"] != uint64(0) {
		t.Fatal("raw unauthorized effect")
	}
}

func TestTrainingPermitExactActionAndAtomicConsume(t *testing.T) {
	c, _ := prefrontal.New(.1, 32)
	now := time.Now()
	v := make([]float64, 16)
	sha, _ := TrainingVectorSHA(v)
	a := TrainingAction{"soul.training.action/1", "N06", "N07", "neural.learn@1.0.0", "fresh-permit-1", "fixture", sha, 8, strings.Repeat("a", 64), strings.Repeat("b", 64), trainingPin}
	key := strings.Repeat("x", 32)
	cost, risk, utility := .01, .01, .9
	raw, _ := json.Marshal(trainingPolicy{"policy", a, now.Add(time.Minute).UnixMilli(), 1, &cost, &risk, &utility})
	reviews := 0
	reviewer := func(ctx context.Context, x TrainingAction) (map[string]any, error) {
		reviews++
		if x != a {
			t.Fatal("wrong action")
		}
		body := map[string]any{"schema": "ccro.training.permit.review/1", "status": "AUTHORIZED_LOCAL_FIXTURE_POLICY", "scope": "EXPLICIT_OPERATOR_DECLARED_DISPOSABLE_POLICY_ONLY", "action_authorized": true, "action": a, "action_sha256": a.SHA(), "max_effects": 1, "issued_at_ms": now.UnixMilli(), "expires_at_ms": now.Add(10 * time.Second).UnixMilli(), "state_mutated": false, "inherited": false}
		b, _ := json.Marshal(body)
		var r map[string]any
		json.Unmarshal(b, &r)
		b, _ = json.Marshal(r)
		h := sha256.Sum256(b)
		r["review_sha256"] = hex.EncodeToString(h[:])
		return r, nil
	}
	s, err := newTrainingPermit(c, reviewer, key, string(raw))
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }
	q, _ := json.Marshal(trainingRequest{a, trainingMAC(key, "issue", a.SHA())})
	if _, err = s.Issue(context.Background(), "N05", a.CorrelationID, string(q)); err == nil || reviews != 0 {
		t.Fatal("wrong owner")
	}
	p, err := s.Issue(context.Background(), "N06", a.CorrelationID, string(q))
	if err != nil || reviews != 1 || p.Token == "" {
		t.Fatal(err)
	}
	if _, err = s.Issue(context.Background(), "N06", a.CorrelationID, string(q)); err == nil || reviews != 1 {
		t.Fatal("duplicate issue")
	}
	msg := protocol.NewMessage("N06", "N07", "command", "neural.learn@1.0.0", v)
	msg.TraceID = a.CorrelationID
	msg.CorrelationID = a.CorrelationID
	msg.Metadata = map[string]string{"training_permit_token": p.Token, "training_permit_proof": trainingMAC(key, "consume", a.SHA(), p.Token), "training_purpose": a.Purpose}
	bad := msg
	bad.Payload = append([]float64{}, v...)
	bad.Payload[0] = .5
	if s.Consume(bad) == nil {
		t.Fatal("altered vector")
	}
	bad = msg
	bad.CorrelationID = "wrong"
	if s.Consume(bad) == nil {
		t.Fatal("wrong correlation")
	}
	var wg sync.WaitGroup
	var successes atomic.Int32
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s.Consume(msg) == nil {
				successes.Add(1)
			}
		}()
	}
	wg.Wait()
	if successes.Load() != 1 || s.Consume(msg) == nil {
		t.Fatal("permit not one-use")
	}
	// Separate service; a structurally valid fixture review expires before consume.
	s, err = newTrainingPermit(c, reviewer, key, string(raw))
	if err != nil {
		t.Fatal(err)
	}
	s.now = func() time.Time { return now }
	p, err = s.Issue(context.Background(), "N06", a.CorrelationID, string(q))
	if err != nil {
		t.Fatal(err)
	}
	msg.Metadata["training_permit_token"] = p.Token
	msg.Metadata["training_permit_proof"] = trainingMAC(key, "consume", a.SHA(), p.Token)
	s.now = func() time.Time { return now.Add(11 * time.Second) }
	if s.Consume(msg) == nil {
		t.Fatal("expired permit")
	}
}
