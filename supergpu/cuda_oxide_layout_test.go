package supergpu

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCUDAOxideHostLayoutAndNoGPUClaims(t *testing.T) {
	root, _ := filepath.Abs("..")
	receipt := os.Getenv("N07_CUDA_OXIDE_TEST_BUILD_RECEIPT")
	if receipt == "" {
		t.Skip("set N07_CUDA_OXIDE_TEST_BUILD_RECEIPT to the verified host-only build receipt")
	}
	a := NewCUDAOxideLayout(receipt, filepath.Join(root, "integrations/external/cuda-oxide"))
	matrix := make([][]float64, 16)
	for r := range matrix {
		matrix[r] = make([]float64, 16)
		for c := range matrix[r] {
			matrix[r][c] = float64(r*16 + c)
		}
	}
	for _, mode := range []string{"k", "mn"} {
		p, err := a.Layout(context.Background(), matrix, mode)
		if err != nil {
			t.Fatal(err)
		}
		if p.GridX != 1 || p.BlockX != 256 || p.GPULaunched || !p.RoundtripVerified || len(p.Values) != 256 || p.Permutation[8] != 128 || p.Values[128] != 8 {
			t.Fatalf("unexpected layout %+v", p)
		}
		if mode == "mn" && p.Permutation[1] != 8 {
			t.Fatal("native MN index lost")
		}
	}
	if _, err := a.Layout(context.Background(), matrix[:7], "k"); err == nil {
		t.Fatal("invalid tile shape accepted")
	}
}
