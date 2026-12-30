package orchestrator

import (
	"context"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"os"
	"path/filepath"
	"testing"
)

func TestMegatronPlanCannotAcceptCallerInventedCountOrReplicas(t *testing.T) {
	e := newMeshGPUHarness(t)
	defer e.Shutdown(context.Background())
	root, _ := filepath.Abs("..")
	if _, err := os.Stat(filepath.Join(root, "integrations/external/megatron-lm/megatron/core/num_microbatches_calculator.py")); err != nil {
		t.Skip("pinned Megatron source not materialized")
	}
	m := supergpu.NewMegatronBatch("/usr/bin/python3", filepath.Join(root, "integrations/megatron-batch/plan.py"), filepath.Join(root, "integrations/external/megatron-lm"))
	if err := RegisterMegatronBatch(e, m); err != nil {
		t.Fatal(err)
	}
	call := func(raw string) (protocol.Result, error) {
		msg := protocol.NewMessage(protocol.N06, protocol.N07, "request", MegatronBatchOperation, nil)
		msg.Metadata["megatron_batch_json"] = raw
		return e.Submit(context.Background(), msg)
	}
	if _, err := call(`{"inputs":[[1],[2],[3]],"micro_batch_size":2,"logical_replicas":99}`); err == nil {
		t.Fatal("fabricated replicas accepted")
	}
	r, err := call(`{"inputs":[[1],[2],[3]],"micro_batch_size":2}`)
	if err != nil || r.Metadata["megatron_batch_json"] == "" {
		t.Fatal(r, err)
	}
}
