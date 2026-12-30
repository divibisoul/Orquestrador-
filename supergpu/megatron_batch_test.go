package supergpu

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestMegatronPreservesActualBatchRowsAndTail(t *testing.T) {
	root, _ := filepath.Abs("..")
	if _, err := os.Stat(filepath.Join(root, "integrations/external/megatron-lm/megatron/core/num_microbatches_calculator.py")); err != nil {
		t.Skip("pinned Megatron source not materialized")
	}
	source := filepath.Join(root, "integrations/external/megatron-lm")
	m := NewMegatronBatch("/usr/bin/python3", filepath.Join(root, "integrations/megatron-batch/plan.py"), source)
	inputs := [][]float64{{1, 2}, {3, 4}, {5, 6}, {7, 8}, {9, 10}}
	proof, err := m.Plan(context.Background(), inputs, 2)
	if err != nil {
		t.Fatal(err)
	}
	if proof.NativeMicrobatches != 2 || len(proof.DeferredIndices) != 1 || proof.DeferredIndices[0] != 4 || proof.DataDiscarded || proof.ComputeExecuted || proof.ScheduleChanged || len(proof.InputSHA256) != 64 {
		t.Fatalf("unexpected proof: %+v", proof)
	}
	if _, err = m.Plan(context.Background(), [][]float64{{}}, 1); err == nil {
		t.Fatal("empty input accepted")
	}
	if NewMegatronBatch("/usr/bin/python3", filepath.Join(root, "integrations/megatron-batch/plan.py"), t.TempDir()).Configured() {
		t.Fatal("missing pinned source advertised")
	}
}
