package rgo

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

type fakeTrinitySource struct{}

func (fakeTrinitySource) RGOTrinity(_ context.Context, _ map[string]any, _ string) (map[string]any, error) {
	return map[string]any{"final_status": "VALIDATED", "stages": []any{
		map[string]any{"stage": "RGO", "cycle_id": "c1", "finding_id": "f1", "output_hash": "sha256:r", "data": map[string]any{"ok": true}},
	}}, nil
}

type fakeHortaSink struct{ calls int }

func (f *fakeHortaSink) CallWithCorrelation(_ context.Context, nucleus, capability string, payload map[string]any, _ string) (map[string]any, error) {
	if nucleus != "N01" || capability != "rgo.hortacore.store" || payload["stage"] != "RGO" {
		return nil, context.Canceled
	}
	f.calls++
	return map[string]any{"payload": map[string]any{
		"persisted":      true,
		"durable":        true,
		"storedInMemory": false,
		"storage_scope":  "DURABLE",
	}}, nil
}

func newTestEngine(t *testing.T) *orchestrator.Engine {
	t.Helper()
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestRegisterTrinityOperationPersistsEveryStageToHortaSink(t *testing.T) {
	e := newTestEngine(t)
	sink := &fakeHortaSink{}
	if err := RegisterTrinityOperation(e, fakeTrinitySource{}, sink); err != nil {
		t.Fatal(err)
	}
	env := map[string]any{"schema_version": "1.0.0"}
	raw, _ := json.Marshal(env)
	result, err := e.Execute(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, map[string]string{
		"rgo_envelope_json": string(raw),
	})
	if err != nil || result.Status != "ok" || sink.calls != 1 {
		t.Fatalf("unexpected result: %#v err=%v calls=%d", result, err, sink.calls)
	}
}

type inconclusiveTrinitySource struct{}

func (inconclusiveTrinitySource) RGOTrinity(_ context.Context, _ map[string]any, _ string) (map[string]any, error) {
	return map[string]any{
		"final_status": "INCONCLUSIVE",
		"stages": []any{
			map[string]any{"stage": "RGO", "cycle_id": "c2", "finding_id": "f2", "output_hash": "sha256:r2", "data": map[string]any{"ok": true}},
		},
	}, nil
}

func TestRegisterTrinityOperationBlocksUnvalidatedResult(t *testing.T) {
	e := newTestEngine(t)
	sink := &fakeHortaSink{}
	if err := RegisterTrinityOperation(e, inconclusiveTrinitySource{}, sink); err != nil {
		t.Fatal(err)
	}
	result, err := e.Execute(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, map[string]string{
		"rgo_envelope_json": `{"schema_version":"1.0.0"}`,
	})
	if err == nil || result.Status != "blocked" {
		t.Fatalf("expected blocked unvalidated result: %#v err=%v", result, err)
	}
}

type processLocalHortaSink struct{ calls int }

func (f *processLocalHortaSink) CallWithCorrelation(_ context.Context, nucleus, capability string, payload map[string]any, _ string) (map[string]any, error) {
	if nucleus != "N01" || capability != "rgo.hortacore.store" {
		return nil, context.Canceled
	}
	f.calls++
	return map[string]any{"payload": map[string]any{
		"persisted":      false,
		"durable":        false,
		"storedInMemory": true,
		"storage_scope":  "PROCESS_LOCAL",
	}}, nil
}

type legacyHortaSink struct{}

func (legacyHortaSink) CallWithCorrelation(_ context.Context, _, _ string, _ map[string]any, _ string) (map[string]any, error) {
	return map[string]any{"payload": map[string]any{"persisted": true}}, nil
}

func decodeTrinityResult(t *testing.T, metadata map[string]string) map[string]any {
	t.Helper()
	var decoded map[string]any
	if err := json.Unmarshal([]byte(metadata["rgo_trinity_result_json"]), &decoded); err != nil {
		t.Fatalf("invalid RGO Trinity result metadata: %v", err)
	}
	return decoded
}

func TestRegisterTrinityOperationDoesNotCallProcessLocalStorageDurable(t *testing.T) {
	e := newTestEngine(t)
	sink := &processLocalHortaSink{}
	if err := RegisterTrinityOperation(e, fakeTrinitySource{}, sink); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]any{"schema_version": "1.0.0"})
	result, err := e.Execute(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, map[string]string{"rgo_envelope_json": string(raw)})
	if err == nil || result.Status != "blocked" || sink.calls != 1 {
		t.Fatalf("process-local Horta receipt must remain non-durable: %#v err=%v calls=%d", result, err, sink.calls)
	}
	decoded := decodeTrinityResult(t, result.Metadata)
	if decoded["hortacore_persisted"] != false || decoded["hortacore_durable"] != false || decoded["hortacore_stored_in_memory"] != true {
		t.Fatalf("incorrect process-local durability projection: %#v", decoded)
	}
	if decoded["hortacore_storage_scope"] != "PROCESS_LOCAL" || decoded["integration_status"] != "VALIDATED_PROCESS_LOCAL_ONLY" {
		t.Fatalf("incorrect process-local integration state: %#v", decoded)
	}
}

func TestRegisterTrinityOperationDoesNotTrustLegacyPersistedFlag(t *testing.T) {
	e := newTestEngine(t)
	if err := RegisterTrinityOperation(e, fakeTrinitySource{}, legacyHortaSink{}); err != nil {
		t.Fatal(err)
	}
	raw, _ := json.Marshal(map[string]any{"schema_version": "1.0.0"})
	result, err := e.Execute(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, map[string]string{"rgo_envelope_json": string(raw)})
	if err == nil || result.Status != "blocked" {
		t.Fatalf("legacy persisted=true without durable receipt must not pass: %#v err=%v", result, err)
	}
	decoded := decodeTrinityResult(t, result.Metadata)
	if decoded["hortacore_storage_scope"] != "UNCONFIRMED" || decoded["integration_status"] != "VALIDATED_HORTA_DURABILITY_UNCONFIRMED" {
		t.Fatalf("legacy receipt was promoted without durable evidence: %#v", decoded)
	}
}
