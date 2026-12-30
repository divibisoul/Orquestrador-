package orchestrator

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"os"
	"path/filepath"
	"testing"
)

func TestCUDAOxideLayoutRejectsGPUClaimsAndRequiresActualMatrix(t *testing.T) {
	e := newMeshGPUHarness(t)
	defer e.Shutdown(context.Background())
	root, _ := filepath.Abs("..")
	receipt := os.Getenv("N07_CUDA_OXIDE_TEST_BUILD_RECEIPT")
	if receipt == "" {
		t.Skip("set N07_CUDA_OXIDE_TEST_BUILD_RECEIPT to the verified host-only build receipt")
	}
	a := supergpu.NewCUDAOxideLayout(receipt, filepath.Join(root, "integrations/external/cuda-oxide"))
	if err := RegisterCUDAOxideLayout(e, a); err != nil {
		t.Fatal(err)
	}
	matrix := make([][]float64, 8)
	for i := range matrix {
		matrix[i] = make([]float64, 8)
	}
	call := func(in map[string]any) (protocol.Result, error) {
		raw, _ := json.Marshal(in)
		m := protocol.NewMessage(protocol.N06, protocol.N07, "request", CUDAOxideLayoutOperation, nil)
		m.Metadata["cuda_layout_json"] = string(raw)
		return e.Submit(context.Background(), m)
	}
	if _, err := call(map[string]any{"matrix": matrix, "layout": "k", "gpu_launched": true}); err == nil {
		t.Fatal("claimed GPU execution accepted")
	}
	if _, err := call(map[string]any{"layout": "k", "rows": 8, "cols": 8}); err == nil {
		t.Fatal("matrix was not observed")
	}
	r, err := call(map[string]any{"matrix": matrix, "layout": "mn"})
	if err != nil || r.Metadata["cuda_layout_json"] == "" {
		t.Fatal(r, err)
	}
}
