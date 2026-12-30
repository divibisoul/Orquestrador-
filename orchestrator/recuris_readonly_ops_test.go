package orchestrator

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/divibisoul/Orquestrador-/learning"
	"github.com/divibisoul/Orquestrador-/protocol"
)

func recurisFixture(t *testing.T) (*RecurisReadOnly, string) {
	t.Helper()
	file := os.Getenv("SOUL_RECURIS_REAL_PAIRED_FILE")
	if file == "" {
		t.Skip("pinned captured development fixture required")
	}
	r, err := NewRecurisReadOnlyFromEnv()
	if err != nil || r == nil {
		t.Fatalf("native config: %v", err)
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if shaRecuris(raw) != "7ba8c1d830156836b06e06fdf5e69961e3836dfd12dd813f5451580aa3eaecac" {
		t.Fatal("fixture integrity mismatch")
	}
	return r, string(raw)
}
func TestRecurisCurrentNativeDevelopmentEvidenceNoMutation(t *testing.T) {
	r, raw := recurisFixture(t)
	e, _ := newEngine(t, 2)
	defer e.Shutdown(context.Background())
	m, err := learning.New(e.neural, e.cortex, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = RegisterLearningOperations(e, m, e.neural); err != nil {
		t.Fatal(err)
	}
	if err = RegisterRecurisReadOnlyAssessment(e, r); err != nil {
		t.Fatal(err)
	}
	beforeM, beforeN := m.Snapshot(), e.neural.Parameters()
	message := protocol.NewMessage("N06", "N07", "command", recurisOperation, nil)
	message.Metadata["recuris_evaluation_json"] = raw
	result, err := e.Submit(context.Background(), message)
	if err != nil || result.Status != "ok" || result.Metadata["epistemic_state"] != "PROJECTED" {
		t.Fatalf("%+v %v", result, err)
	}
	var receipt map[string]any
	if err = json.Unmarshal([]byte(result.Metadata["assessment_json"]), &receipt); err != nil {
		t.Fatal(err)
	}
	a := receipt["assessment"].(map[string]any)
	v := a["verdict"].(map[string]any)
	if a["paired_cases"] != float64(195) || a["disposition"] != "DEVELOPMENT_ONLY" || len(a["unpaired_candidate_only"].([]any)) != 8 || v["accept"] != false || v["net"] != float64(0) || !reflect.DeepEqual(v["ci"], []any{float64(0), float64(0)}) || a["promotion_allowed"] != false || receipt["original_input_sha256"] != shaRecuris([]byte(raw)) || receipt["grf_state_constructed"] != false {
		t.Fatal(receipt)
	}
	if !reflect.DeepEqual(beforeM, m.Snapshot()) || !reflect.DeepEqual(beforeN, e.neural.Parameters()) || message.Metadata["recuris_evaluation_json"] != raw {
		t.Fatal("assessment changed machine, neural parameters or input")
	}
	t.Logf("actual native development pairs=195 candidate-only=8 verdict=%v unchanged_machine=true unchanged_neural_parameters=true", v)
}
func TestRecurisCurrentPositiveFixtureDoesNotAuthorize(t *testing.T) {
	r, raw := recurisFixture(t)
	var ev map[string]any
	_ = json.Unmarshal([]byte(raw), &ev)
	left, right := map[string]any{}, map[string]any{}
	for i := 0; i < 16; i++ {
		k := string(rune('a' + i))
		left[k] = []float64{0}
		right[k] = []float64{1}
	}
	ev["baseline"], ev["candidate"], ev["scope"] = left, right, "HELD_OUT_DECLARED"
	ev["evaluation_id"] = "synthetic-positive-not-holdout-proof"
	ev["unpaired_candidate_only"], ev["unpaired_baseline_only"] = []any{}, []any{}
	body, _ := json.Marshal(ev)
	receipt, err := r.assess(context.Background(), string(body))
	if err != nil {
		t.Fatal(err)
	}
	a := receipt["assessment"].(map[string]any)
	v := a["verdict"].(map[string]any)
	if v["accept"] != true || a["promotion_allowed"] != false || a["disposition"] != "INDEPENDENT_REVIEW_REQUIRED" || a["evidence_status"] != "DECLARED_REFERENCES_NOT_INDEPENDENTLY_ATTESTED" || receipt["sara_authorization_observed"] != false {
		t.Fatal(receipt)
	}
	t.Log("synthetic positive gate accepted statistics; independent review required; no promotion")
}
func TestRecurisCurrentStrictRejectionAndOptIn(t *testing.T) {
	r, raw := recurisFixture(t)
	ctx := context.Background()
	for _, bad := range []string{`{"evaluation_id":"first","evaluation_id":"second"}`, strings.Repeat("x", recurisInputMax+1)} {
		if _, err := r.assess(ctx, bad); err == nil {
			t.Fatal("invalid input accepted")
		}
	}
	var ev map[string]any
	_ = json.Unmarshal([]byte(raw), &ev)
	ev["unpaired_candidate_only"], ev["unpaired_baseline_only"] = []any{"overlap"}, []any{"overlap"}
	body, _ := json.Marshal(ev)
	if _, err := r.assess(ctx, string(body)); err == nil {
		t.Fatal("overlapping unmatched strata accepted")
	}
	ev["evaluation_id"] = "invalid\ncontrol"
	ev["unpaired_baseline_only"] = []any{}
	body, _ = json.Marshal(ev)
	if _, err := r.assess(ctx, string(body)); err == nil {
		t.Fatal("control ID accepted")
	}
	r.slot <- struct{}{}
	if _, err := r.assess(ctx, raw); err == nil || err.Error() != "RECURIS_ASSESSMENT_BUSY" {
		t.Fatal("concurrent bound not respected")
	}
	<-r.slot
	fake := filepath.Join(t.TempDir(), "fake.py")
	if err := os.WriteFile(fake, []byte("print('unreviewed')"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("N07_RECURIS_RUNNER", fake)
	if _, err := NewRecurisReadOnlyFromEnv(); err == nil {
		t.Fatal("unreviewed runner accepted")
	}
	t.Setenv("N07_RECURIS_ASSESSMENT", "0")
	if got, err := NewRecurisReadOnlyFromEnv(); got != nil || err != nil {
		t.Fatal("disabled registered")
	}
	var o recurisLimitedOutput
	if _, err := o.Write(make([]byte, recurisOutputMax+1)); err == nil {
		t.Fatal("unbounded output")
	}
}
