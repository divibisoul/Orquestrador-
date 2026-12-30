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
	"reflect"
	"time"
)

const MegatronSourcePin = "160561d12927b36b1429ac35f86793cb2ece0ec6"
const megatronSourceFile = "megatron/core/num_microbatches_calculator.py"
const megatronSourceSHA = "a540540481321f233a23355bd5857854e3bfc86d36e69f611d1c7b66dd8d494f"
const megatronBridgeSHA = "c2bc38d98bb19109fcc58169b7d9c7a01286d12608b9685359875632890f917b"
const megatronScope = "SINGLE_N07_LOGICAL_BATCH_PLANNING_NO_TRAINING_OR_ALLOCATION"

type MegatronBatchReceipt struct {
	Pin                string  `json:"source_pin"`
	SHA                string  `json:"source_sha256"`
	NativeEngine       string  `json:"native_engine"`
	Scope              string  `json:"scope"`
	GlobalBatchSize    int     `json:"global_batch_size"`
	MicroBatchSize     int     `json:"micro_batch_size"`
	LogicalReplicas    int     `json:"logical_replicas"`
	NativeMicrobatches int     `json:"native_microbatches"`
	RunningBatchSize   int     `json:"running_batch_size"`
	FullIndices        [][]int `json:"complete_batch_indices"`
	DeferredIndices    []int   `json:"deferred_indices"`
	DataDiscarded      bool    `json:"data_discarded"`
	ComputeExecuted    bool    `json:"compute_executed"`
	ScheduleChanged    bool    `json:"schedule_changed"`
	InputSHA256        string  `json:"input_sha256"`
}
type MegatronBatch struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewMegatronBatch(python, bridge, source string) *MegatronBatch {
	return &MegatronBatch{python, bridge, source, make(chan struct{}, 2)}
}
func NewMegatronBatchFromEnv() *MegatronBatch {
	return NewMegatronBatch(os.Getenv("N07_MEGATRON_PYTHON"), os.Getenv("N07_MEGATRON_BRIDGE"), os.Getenv("N07_MEGATRON_SOURCE"))
}
func checkedMegatronBytes(path, want string, limit int64) ([]byte, error) {
	return pinNativeBytes(path, want, limit, "MEGATRON_SOURCE_UNVERIFIED")
}

func (a *MegatronBatch) bridgeBytes() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("MEGATRON_BRIDGE_UNCONFIGURED")
	}
	if _, err := checkedMegatronBytes(filepath.Join(a.source, megatronSourceFile), megatronSourceSHA, 1<<20); err != nil {
		return nil, err
	}
	return checkedMegatronBytes(a.bridge, megatronBridgeSHA, 65536)
}
func (a *MegatronBatch) Configured() bool { _, err := a.bridgeBytes(); return err == nil }

type megatronOutput struct{ b bytes.Buffer }

func (o *megatronOutput) Write(p []byte) (int, error) {
	if len(p) > 8192-o.b.Len() {
		return 0, errors.New("MEGATRON_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
func validateBatchRows(inputs [][]float64, micro int) error {
	if len(inputs) < 1 || len(inputs) > 64 || micro < 1 || micro > len(inputs) {
		return errors.New("MEGATRON_BATCH_BOUND")
	}
	for _, row := range inputs {
		if len(row) < 1 || len(row) > 256 {
			return errors.New("MEGATRON_VECTOR_BOUND")
		}
		for _, v := range row {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return errors.New("MEGATRON_VECTOR_INVALID")
			}
		}
	}
	return nil
}
func verifyMegatronPlan(v MegatronBatchReceipt, count, micro int) bool {
	if v.Pin != MegatronSourcePin || v.SHA != megatronSourceSHA || v.NativeEngine != "Megatron.ConstantNumMicroBatchesCalculator" || v.Scope != megatronScope || v.GlobalBatchSize != count || v.MicroBatchSize != micro || v.LogicalReplicas != 1 || v.NativeMicrobatches != count/micro || v.RunningBatchSize != (count/micro)*micro || v.DataDiscarded || v.ComputeExecuted || v.ScheduleChanged || v.InputSHA256 != "" {
		return false
	}
	groups := [][]int{}
	deferred := []int{}
	for i := 0; i < v.RunningBatchSize; i += micro {
		group := []int{}
		for j := i; j < i+micro; j++ {
			group = append(group, j)
		}
		groups = append(groups, group)
	}
	for i := v.RunningBatchSize; i < count; i++ {
		deferred = append(deferred, i)
	}
	return reflect.DeepEqual(groups, v.FullIndices) && reflect.DeepEqual(deferred, v.DeferredIndices)
}
func (a *MegatronBatch) Plan(ctx context.Context, inputs [][]float64, micro int) (MegatronBatchReceipt, error) {
	var v MegatronBatchReceipt
	if err := validateBatchRows(inputs, micro); err != nil {
		return v, err
	}
	if ctx == nil {
		return v, errors.New("MEGATRON_CONTEXT_REQUIRED")
	}
	bridge, err := a.bridgeBytes()
	if err != nil {
		return v, err
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return v, errors.New("MEGATRON_BUSY")
	}
	// Pass the actual batch size, never the vector content, across the native adapter.
	raw, _ := json.Marshal(map[string]int{"count": len(inputs), "micro_batch_size": micro})
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	o := &megatronOutput{}
	cmd.Stdout = o
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return v, errors.New("MEGATRON_NATIVE_UNCONFIRMED")
	}
	if err = json.Unmarshal(o.b.Bytes(), &v); err != nil || !verifyMegatronPlan(v, len(inputs), micro) {
		return MegatronBatchReceipt{}, errors.New("MEGATRON_RECEIPT_INVALID")
	}
	// Hash the exact validated Go numeric batch as a local lineage witness.
	batch, err := json.Marshal(inputs)
	if err != nil {
		return MegatronBatchReceipt{}, err
	}
	sum := sha256.Sum256(batch)
	v.InputSHA256 = hex.EncodeToString(sum[:])
	return v, nil
}
