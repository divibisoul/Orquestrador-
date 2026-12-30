package supergpu

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

const CUDAOxidePin = "1ad9bfc5241322ceeccb3f9182f2a188a648bd08"
const cudaLaunchSHA = "6e87f1275a2919c762e0f3e276f87a93a3cb9049cf535ff84a7846d54352720d"
const cudaTilingSHA = "b6a3054ac28ba7cc386aa1036e7d36a54ef45ad67ef9d4613338afa53f07056f"
const cudaExtractSHA = "6fdc2c525d7bc2a1f04bc02ef3fc054be7f1623e5c7fd466bc189e8941ca761f"
const cudaRunnerSHA = "e9ade0ee76eb3ffd8c52c42ff224e7f51e0159e0633be74e98b6f56ca3cbf003"

type CUDAOxideBuildReceipt struct {
	Pin       string            `json:"source_pin"`
	Sources   map[string]string `json:"source_sha256"`
	Extract   string            `json:"native_tiling_extract_sha256"`
	Runner    string            `json:"runner_sha256"`
	Binary    string            `json:"binary"`
	BinarySHA string            `json:"binary_sha256"`
	Rustc     string            `json:"rustc"`
	GPU       bool              `json:"gpu_launched"`
}
type CUDAOxideNative struct {
	Pin            string `json:"source_pin"`
	Engine         string `json:"native_engine"`
	Rows           int    `json:"rows"`
	Cols           int    `json:"cols"`
	Layout         string `json:"layout"`
	GridX          int    `json:"grid_x"`
	BlockX         int    `json:"block_x"`
	SharedMemBytes int    `json:"shared_mem_bytes"`
	Permutation    []int  `json:"permutation"`
	GPULaunched    bool   `json:"gpu_launched"`
}
type CUDAOxideReceipt struct {
	CUDAOxideNative
	Scope             string    `json:"scope"`
	Values            []float64 `json:"host_layout_values"`
	RowMajorSHA256    string    `json:"row_major_sha256"`
	LayoutSHA256      string    `json:"layout_sha256"`
	BinarySHA256      string    `json:"binary_sha256"`
	RoundtripVerified bool      `json:"roundtrip_verified"`
	F16Encoded        bool      `json:"f16_encoded"`
}
type CUDAOxideLayout struct {
	receipt, source string
	slots           chan struct{}
}

func NewCUDAOxideLayout(receipt, source string) *CUDAOxideLayout {
	return &CUDAOxideLayout{receipt, source, make(chan struct{}, 2)}
}
func NewCUDAOxideLayoutFromEnv() *CUDAOxideLayout {
	return NewCUDAOxideLayout(os.Getenv("N07_CUDA_OXIDE_BUILD_RECEIPT"), os.Getenv("N07_CUDA_OXIDE_SOURCE"))
}
func (a *CUDAOxideLayout) verified() (CUDAOxideBuildReceipt, []byte, error) {
	var r CUDAOxideBuildReceipt
	fail := func() (CUDAOxideBuildReceipt, []byte, error) {
		return CUDAOxideBuildReceipt{}, nil, errors.New("CUDA_OXIDE_BUILD_UNVERIFIED")
	}
	if a == nil || !filepath.IsAbs(a.receipt) || !filepath.IsAbs(a.source) {
		return fail()
	}
	f, err := os.Open(a.receipt)
	if err != nil {
		return fail()
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > 16384 {
		return fail()
	}
	raw, err := io.ReadAll(io.LimitReader(f, 16385))
	if err != nil || len(raw) > 16384 || json.Unmarshal(raw, &r) != nil {
		return fail()
	}
	if r.Pin != CUDAOxidePin || r.Extract != cudaExtractSHA || r.Runner != cudaRunnerSHA || r.GPU || r.Rustc == "" || !filepath.IsAbs(r.Binary) || len(r.BinarySHA) != 64 || len(r.Sources) != 2 {
		return fail()
	}
	for path, want := range map[string]string{"crates/cuda-core/src/launch.rs": cudaLaunchSHA, "crates/cuda-host/src/tiling.rs": cudaTilingSHA} {
		if r.Sources[path] != want {
			return fail()
		}
		if _, err := pinNativeBytes(filepath.Join(a.source, path), want, 1<<20, "CUDA_OXIDE_SOURCE_UNVERIFIED"); err != nil {
			return fail()
		}
	}
	binary, err := pinNativeBytes(r.Binary, r.BinarySHA, 32<<20, "CUDA_OXIDE_BINARY_UNVERIFIED")
	if err != nil {
		return fail()
	}
	return r, binary, nil
}
func (a *CUDAOxideLayout) Configured() bool { _, _, err := a.verified(); return err == nil }
func validateCUDA(matrix [][]float64, mode string) (int, int, error) {
	rows := len(matrix)
	if rows < 8 || rows > 64 || rows%8 != 0 || mode != "k" && mode != "mn" {
		return 0, 0, errors.New("CUDA_OXIDE_LAYOUT_INVALID")
	}
	cols := len(matrix[0])
	if cols < 8 || cols > 64 || cols%8 != 0 {
		return 0, 0, errors.New("CUDA_OXIDE_LAYOUT_INVALID")
	}
	for _, r := range matrix {
		if len(r) != cols {
			return 0, 0, errors.New("CUDA_OXIDE_RAGGED_MATRIX")
		}
		for _, v := range r {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return 0, 0, errors.New("CUDA_OXIDE_VALUE_INVALID")
			}
		}
	}
	return rows, cols, nil
}

type oxideOutput struct{ b bytes.Buffer }

func (o *oxideOutput) Write(p []byte) (int, error) {
	if len(p) > 65536-o.b.Len() {
		return 0, errors.New("CUDA_OXIDE_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
func verifyCUDA(v CUDAOxideNative, rows, cols int, mode string) bool {
	n := rows * cols
	if v.Pin != CUDAOxidePin || v.Engine != "cuda-oxide.LaunchConfig.for_num_elems+tiling_index" || v.Rows != rows || v.Cols != cols || v.Layout != mode || v.GridX != (n+255)/256 || v.BlockX != 256 || v.SharedMemBytes != 0 || v.GPULaunched || len(v.Permutation) != n {
		return false
	}
	used := make([]bool, n)
	for i, dst := range v.Permutation {
		r, c := i/cols, i%cols
		tile := (c/8)*(rows/8) + (r / 8)
		expected := tile * 64
		if mode == "k" {
			expected += (r%8)*8 + c%8
		} else {
			expected += (c%8)*8 + r%8
		}
		if dst != expected || dst < 0 || dst >= n || used[dst] {
			return false
		}
		used[dst] = true
	}
	return true
}
func (a *CUDAOxideLayout) Layout(ctx context.Context, matrix [][]float64, mode string) (CUDAOxideReceipt, error) {
	var out CUDAOxideReceipt
	rows, cols, err := validateCUDA(matrix, mode)
	if err != nil {
		return out, err
	}
	if ctx == nil {
		return out, errors.New("CUDA_OXIDE_CONTEXT_REQUIRED")
	}
	r, binary, err := a.verified()
	if err != nil {
		return out, err
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return out, errors.New("CUDA_OXIDE_BUSY")
	}
	// Run the exact verified bytes, not a path that can be swapped after checking.
	dir, err := os.MkdirTemp("", "soul-oxide-host-")
	if err != nil {
		return out, err
	}
	defer os.RemoveAll(dir)
	exe := filepath.Join(dir, "layout")
	if err = os.WriteFile(exe, binary, 0700); err != nil {
		return out, err
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, strconv.Itoa(rows), strconv.Itoa(cols), mode)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	buf := &oxideOutput{}
	cmd.Stdout = buf
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return out, errors.New("CUDA_OXIDE_NATIVE_UNCONFIRMED")
	}
	if err = json.Unmarshal(buf.b.Bytes(), &out.CUDAOxideNative); err != nil || !verifyCUDA(out.CUDAOxideNative, rows, cols, mode) {
		return CUDAOxideReceipt{}, errors.New("CUDA_OXIDE_RECEIPT_INVALID")
	}
	out.Values = make([]float64, rows*cols)
	for i, dst := range out.Permutation {
		out.Values[dst] = matrix[i/cols][i%cols]
	}
	for i, dst := range out.Permutation {
		if math.Float64bits(matrix[i/cols][i%cols]) != math.Float64bits(out.Values[dst]) {
			return CUDAOxideReceipt{}, errors.New("CUDA_OXIDE_ROUNDTRIP_INVALID")
		}
	}
	input, _ := json.Marshal(matrix)
	layout, _ := json.Marshal(out.Values)
	ih, lh := sha256.Sum256(input), sha256.Sum256(layout)
	out.RowMajorSHA256 = hex.EncodeToString(ih[:])
	out.LayoutSHA256 = hex.EncodeToString(lh[:])
	out.BinarySHA256 = r.BinarySHA
	out.RoundtripVerified = true
	out.Scope = "HOST_NUMERIC_TILE_LAYOUT_AND_GEOMETRY_NOT_F16_ENCODING_OR_GPU_LAUNCH"
	return out, nil
}
