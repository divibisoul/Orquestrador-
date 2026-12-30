package orchestrator

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/learning"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"testing"
	"time"
)

type matrixOwnerFixture struct {
	wrongPin    bool
	wrongNested bool
	valid       bool
}

func (f matrixOwnerFixture) matrix() map[string]any {
	nested := matrixNestedSHA
	if f.wrongNested {
		nested = "incorrect"
	}
	return map[string]any{"valid": true, "position_count": float64(27), "model_hash_sha256": matrixProofHash("fixture-matrix"), "nested_foundations": map[string]any{"sha256": nested, "valid": true, "identity_count": float64(6), "pair_count": float64(3)}, "nested_runtime": map[string]any{"valid": true, "fixture": true, "raw_state_preserved": true, "traversal_complete": true, "runtime_network_observed": false, "semantic_execution": false}, "sandhi_network": map[string]any{"valid": true, "new_count": float64(24), "prior_count": float64(33), "scope": "STRUCTURAL_ONLY"}}
}
func (f matrixOwnerFixture) CCROValidate(_ context.Context, corr string) (map[string]any, error) {
	return map[string]any{"operation": "sara.ccro.validate", "correlation_id": corr, "result": map[string]any{"valid": f.valid, "status": "PASS", "state_mutated": false, "dependency_pin_valid": !f.wrongPin, "package_record_valid": true, "trace_integrity": true, "provenance_integrity": true, "matrix": f.matrix()}}, nil
}
func (f matrixOwnerFixture) CCRODescribe(context.Context, string) (map[string]any, error) {
	return map[string]any{"available": true, "expected_commit": matrixProofPin, "dependency_pin_valid": !f.wrongPin, "package_record_valid": true, "matrix": f.matrix()}, nil
}
func matrixFixture(t *testing.T, owner matrixOwnerFixture) (*matrixProofService, *learning.Machine, *neural.Network) {
	t.Helper()
	n, _ := neural.New(8, .05)
	c, _ := prefrontal.New(.1, 32)
	e, err := New(n, c, supergpu.New(nil))
	if err != nil {
		t.Fatal(err)
	}
	m, err := learning.New(n, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = RegisterLearningOperations(e, m, n); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Shutdown(context.Background()) })
	return &matrixProofService{e: e, owner: owner, seen: map[string]matrixProofAdmission{}}, m, n
}
func matrixFixtureMessage(corr string) protocol.Message {
	m := protocol.NewMessage("N01", "N07", "command", MatrixRoleProofOperation, nil)
	m.CorrelationID = corr
	if m.Metadata == nil {
		m.Metadata = map[string]string{}
	}
	m.Metadata["matrix_role_proof_json"] = `{"mode":"bounded-learning-fixture","allow_fixture_learning":true}`
	return m
}
func TestMatrixSixRolesOneActualNativeEffect(t *testing.T) {
	s, m, n := matrixFixture(t, matrixOwnerFixture{valid: true})
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	msg := matrixFixtureMessage("role-fixture-1")
	result, err := s.handle(ctx, msg)
	if err != nil {
		t.Fatal(err, result)
	}
	var r matrixProofReceipt
	if json.Unmarshal([]byte(result.Metadata["matrix_role_proof_json"]), &r) != nil {
		t.Fatal(result)
	}
	if !r.Complete || r.State != "LOCAL_ROLE_PROOF_COMPLETE" || r.CanonicalFruitVerified || r.RuntimeNetworkObserved || len(r.Steps) != 18 || len(r.Pairs) != 3 || len(r.Cross) != 2 || r.NativeEffect != "APPLIED" {
		t.Fatal(r)
	}
	for i, st := range r.Steps {
		if !matrixProofStepValid(st) || st.Identity != matrixRoles[i/3] || st.Phase != matrixPhases[i%3] {
			t.Fatal(st)
		}
		if i > 0 && st.Previous != r.Steps[i-1].Hash {
			t.Fatal("broken causal link", st)
		}
	}
	for _, p := range r.Pairs {
		if !matrixProofPairValid(p) {
			t.Fatal(p)
		}
	}
	for i, x := range r.Cross {
		if x.Forward != r.Pairs[i].Hash || x.Return != r.Pairs[i+1].Hash || x.ConsumingBegin != r.Steps[(i+1)*6].Hash {
			t.Fatal(x)
		}
	}
	if m.Snapshot().Supervised != 1 || n.Parameters()["learning_steps"] != uint64(1) {
		t.Fatal(m.Snapshot(), n.Parameters())
	}
	again, err := s.handle(ctx, msg)
	if err != nil {
		t.Fatal(err)
	}
	var replay map[string]any
	_ = json.Unmarshal([]byte(again.Metadata["matrix_role_proof_json"]), &replay)
	if replay["state"] != "REPLAY_NO_EFFECT" || m.Snapshot().Supervised != 1 {
		t.Fatal(replay, m.Snapshot())
	}
}
func TestMatrixGatePinAndAuthFailBeforeLearning(t *testing.T) {
	for _, owner := range []matrixOwnerFixture{{valid: false}, {valid: true, wrongPin: true}, {valid: true, wrongNested: true}} {
		s, m, n := matrixFixture(t, owner)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		result, e := s.handle(ctx, matrixFixtureMessage("bad-gate"))
		cancel()
		if e == nil || m.Snapshot().Supervised != 0 || n.Parameters()["learning_steps"] != uint64(0) {
			t.Fatal(result, e, m.Snapshot())
		}
	}
	s, m, _ := matrixFixture(t, matrixOwnerFixture{valid: true})
	msg := matrixFixtureMessage("wrong-peer")
	msg.Source = "N02"
	if _, e := s.handle(context.Background(), msg); e == nil {
		t.Fatal("unauthorized source")
	}
	msg = matrixFixtureMessage("wrong-vector")
	msg.Metadata["matrix_role_proof_json"] = `{"mode":"bounded-learning-fixture","allow_fixture_learning":true,"values":[99]}`
	if _, e := s.handle(context.Background(), msg); e == nil {
		t.Fatal("arbitrary vector")
	}
	if m.Snapshot().Supervised != 0 {
		t.Fatal("unauthorized effect")
	}
}
func TestMatrixRoleCausalHashRejectsWrongRootOrMiddle(t *testing.T) {
	h := matrixProofHash("root input")
	r := matrixProofReceipt{Instance: "fixture", RequestSHA: h}
	if _, e := r.step(0, "BEGINNING", "validate", matrixProofHash("forged"), map[string]any{}); e == nil {
		t.Fatal("forged predecessor accepted")
	}
	first, e := r.step(0, "BEGINNING", "validate", h, map[string]any{"accepted": true})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = r.step(0, "MIDDLE", "native", matrixProofHash("unrelated"), map[string]any{}); e == nil {
		t.Fatal("unrelated predecessor accepted")
	}
	if _, e = r.step(0, "MIDDLE", "native", first.Hash, map[string]any{}); e != nil {
		t.Fatal(e)
	}
}
func TestMatrixProofDisabledAndNoStoreConfiguration(t *testing.T) {
	s, _, _ := matrixFixture(t, matrixOwnerFixture{valid: true})
	t.Setenv("N07_MATRIX_ROLE_PROOF_ENABLED", "false")
	if e := RegisterMatrixRoleProof(s.e, nil, false); e != nil {
		t.Fatal(e)
	}
	for _, op := range s.e.Operations() {
		if op == MatrixRoleProofOperation {
			t.Fatal("disabled operation registered")
		}
	}
	t.Setenv("N07_MATRIX_ROLE_PROOF_ENABLED", "true")
	if e := RegisterMatrixRoleProof(s.e, s.owner, false); e == nil {
		t.Fatal("persistent store not rejected")
	}
}
