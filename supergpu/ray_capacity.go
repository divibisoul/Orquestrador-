package supergpu

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"time"
)

const RayCapacityPin = "9b6495fc965c3a231417854bb8cfe8a8fdf0d305"
const rayBridgeSHA = "0b5cf4d21dd020bf44c4784ac3b37d29d3311404d173cba5694288dfb5f4c9f7"
const rayScope = "OBSERVED_N07_GO_PARALLELISM_AND_EXCLUSIVE_ACCELERATOR_AVAILABILITY_NOT_ALLOCATION"

var raySourceSHA = map[string]string{
	"python/ray/autoscaler/_private/resource_demand_scheduler.py": "0f4e59bf32ec7a67fa800367f17b7d4b8f48c4f2b30210f910207e0a2bff5c27",
	"src/ray/common/constants.h":                                  "341b6561b69840d2af585fea29b013b9af69eaa2093e797b52559de6ddd768e2",
	"python/ray/includes/common.pxi":                              "788711b0213df0403d982179af32def7416fbe6755b4105c0be06d51864b2e61",
}

type RayDemand struct {
	Kind  string `json:"kind"`
	Units int    `json:"units"`
}
type RaySnapshot struct {
	CPUParallelism  int `json:"cpu_parallelism"`
	AcceleratorFree int `json:"accelerator_free"`
}
type RayCapacityReceipt struct {
	Pin                    string            `json:"source_pin"`
	SHA                    map[string]string `json:"source_sha256"`
	NativeEngine           string            `json:"native_engine"`
	Scope                  string            `json:"scope"`
	Snapshot               RaySnapshot       `json:"snapshot"`
	Demands                []RayDemand       `json:"demands"`
	Residual               []map[string]int  `json:"residual"`
	Remaining              []map[string]int  `json:"remaining_capacity"`
	ResourceAllocated      bool              `json:"resource_allocated"`
	SchedulerPolicyChanged bool              `json:"scheduler_policy_changed"`
}
type RayCapacity struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewRayCapacity(python, bridge, source string) *RayCapacity {
	return &RayCapacity{python, bridge, source, make(chan struct{}, 2)}
}
func NewRayCapacityFromEnv() *RayCapacity {
	return NewRayCapacity(os.Getenv("N07_RAY_PYTHON"), os.Getenv("N07_RAY_BRIDGE"), os.Getenv("N07_RAY_SOURCE"))
}
func (a *RayCapacity) bridgeBytes() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("RAY_BRIDGE_UNCONFIGURED")
	}
	f, e := os.Open(a.bridge)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() || st.Size() > 65536 {
		return nil, errors.New("RAY_BRIDGE_UNVERIFIED")
	}
	b, e := io.ReadAll(io.LimitReader(f, 65537))
	if e != nil || len(b) > 65536 {
		return nil, errors.New("RAY_BRIDGE_UNVERIFIED")
	}
	sum := sha256.Sum256(b)
	if hex.EncodeToString(sum[:]) != rayBridgeSHA {
		return nil, errors.New("RAY_BRIDGE_UNVERIFIED")
	}
	return b, nil
}
func (a *RayCapacity) Configured() bool {
	if _, e := a.bridgeBytes(); e != nil {
		return false
	}
	for rel, want := range raySourceSHA {
		f, e := os.Open(filepath.Join(a.source, rel))
		if e != nil {
			return false
		}
		st, e := f.Stat()
		if e != nil || !st.Mode().IsRegular() || st.Size() > 1<<20 {
			f.Close()
			return false
		}
		b, e := io.ReadAll(io.LimitReader(f, (1<<20)+1))
		f.Close()
		if e != nil || len(b) > 1<<20 {
			return false
		}
		sum := sha256.Sum256(b)
		if hex.EncodeToString(sum[:]) != want {
			return false
		}
	}
	return true
}
func (r *Runtime) raySnapshot() (RaySnapshot, error) {
	if r == nil {
		return RaySnapshot{}, errors.New("RAY_RUNTIME_UNAVAILABLE")
	}
	r.Discover()
	r.mu.RLock()
	defer r.mu.RUnlock()
	if r.closed || len(r.devices) == 0 {
		return RaySnapshot{}, errors.New("RAY_RUNTIME_UNAVAILABLE")
	}
	now := time.Now()
	out := RaySnapshot{}
	for _, d := range r.devices {
		if !d.Available {
			continue
		}
		if d.Backend == "cpu" {
			out.CPUParallelism = runtime.GOMAXPROCS(0)
			continue
		}
		// CPU is shareable, not an exclusive lease. Only non-CPU available
		// devices contribute discrete accelerator lease capacity.
		if res, busy := r.reserved[d.ID]; busy && (res.ExpiresAt.IsZero() || !now.After(res.ExpiresAt)) {
			continue
		}
		out.AcceleratorFree++
	}
	if out.CPUParallelism < 0 || out.CPUParallelism > 4096 || out.AcceleratorFree > 64 {
		return RaySnapshot{}, errors.New("RAY_SNAPSHOT_BOUND")
	}
	return out, nil
}

type rayOutput struct{ b bytes.Buffer }

func (o *rayOutput) Write(p []byte) (int, error) {
	if len(p) > 65536-o.b.Len() {
		return 0, errors.New("RAY_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
func validateRayDemands(d []RayDemand) error {
	if len(d) < 1 || len(d) > 64 {
		return errors.New("RAY_DEMAND_BOUND")
	}
	for _, x := range d {
		if x.Units < 1 || x.Units > 4096 || x.Kind != "CPU_PARALLELISM" && x.Kind != "ACCELERATOR_LEASE" || x.Kind == "ACCELERATOR_LEASE" && x.Units != 1 {
			return errors.New("RAY_DEMAND_INVALID")
		}
	}
	return nil
}

// Verify the restricted two-class receipt against the observed snapshot.
// This verifier cannot manufacture a native receipt or allocate resources.
func verifyRayReceipt(v RayCapacityReceipt, s RaySnapshot, d []RayDemand) bool {
	if v.Pin != RayCapacityPin || v.NativeEngine != "Ray.get_bin_pack_residual" || v.Scope != rayScope || v.ResourceAllocated || v.SchedulerPolicyChanged || !reflect.DeepEqual(v.SHA, raySourceSHA) || v.Snapshot != s || !reflect.DeepEqual(v.Demands, d) {
		return false
	}
	sorted := append([]RayDemand{}, d...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Units != sorted[j].Units {
			return sorted[i].Units > sorted[j].Units
		}
		return sorted[i].Kind > sorted[j].Kind
	})
	cpu, acc := s.CPUParallelism, s.AcceleratorFree
	unmet := []map[string]int{}
	for _, x := range sorted {
		if x.Kind == "CPU_PARALLELISM" && x.Units <= cpu {
			cpu -= x.Units
		} else if x.Kind == "ACCELERATOR_LEASE" && acc > 0 {
			acc--
		} else {
			unmet = append(unmet, map[string]int{x.Kind: x.Units})
		}
	}
	left := []map[string]int{{"CPU_PARALLELISM": cpu}}
	for i := 0; i < s.AcceleratorFree; i++ {
		remaining := 0
		if i >= s.AcceleratorFree-acc {
			remaining = 1
		}
		left = append(left, map[string]int{"ACCELERATOR_LEASE": remaining})
	}
	return reflect.DeepEqual(unmet, v.Residual) && reflect.DeepEqual(left, v.Remaining)
}
func (a *RayCapacity) Audit(ctx context.Context, r *Runtime, demands []RayDemand) (RayCapacityReceipt, error) {
	var v RayCapacityReceipt
	if err := validateRayDemands(demands); err != nil {
		return v, err
	}
	if ctx == nil {
		return v, errors.New("RAY_CONTEXT_REQUIRED")
	}
	b, e := a.bridgeBytes()
	if e != nil {
		return v, e
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return v, errors.New("RAY_AUDIT_BUSY")
	}
	snap, e := r.raySnapshot()
	if e != nil {
		return v, e
	}
	raw, e := json.Marshal(map[string]any{"snapshot": snap, "demands": demands})
	if e != nil || len(raw) > 65536 {
		return v, errors.New("RAY_INPUT_BOUND")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(b), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &rayOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if e = cmd.Run(); e != nil {
		return v, errors.New("RAY_NATIVE_UNCONFIRMED")
	}
	if e = json.Unmarshal(out.b.Bytes(), &v); e != nil || !verifyRayReceipt(v, snap, demands) {
		return RayCapacityReceipt{}, errors.New("RAY_RECEIPT_INVALID")
	}
	return v, nil
}
