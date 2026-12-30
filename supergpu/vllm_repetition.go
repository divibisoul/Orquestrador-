package supergpu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"time"
)

const VLLMSourcePin = "7dfe3338d5f15dd3ccb233326aa65fde46e427ad"
const vllmBridgeSHA = "068d36a9fd737f779f25fb2287fd9706bc2b9e3352e6ec7837f55ed3e4b3899b"

var vllmSourceFiles = map[string]string{"vllm/v1/core/sched/utils.py": "b6583424b6da15000545cd926ec887ee591bae8a56e6734b8ddf8f9e8f90cc4b", "vllm/sampling_params.py": "3c37c655a0a60851e3d96d946eb10d1cbb347dee6cd143f38a7fc18c6f66dd8b"}

type VLLMInput struct {
	Tokens []int64 `json:"token_ids"`
	Min    int     `json:"min_pattern_size"`
	Max    int     `json:"max_pattern_size"`
	Count  int     `json:"min_count"`
}
type VLLMReceipt struct {
	Pin               string            `json:"source_pin"`
	SHA               map[string]string `json:"source_sha256"`
	Engine            string            `json:"native_engine"`
	Scope             string            `json:"scope"`
	TokenCount        int               `json:"token_count"`
	Min               int               `json:"min_pattern_size"`
	Max               int               `json:"max_pattern_size"`
	Count             int               `json:"min_count"`
	Detected          bool              `json:"repetition_detected"`
	InferenceExecuted bool              `json:"inference_executed"`
	GenerationStopped bool              `json:"generation_stopped"`
	TokensReturned    bool              `json:"token_ids_returned"`
}
type VLLMRepetition struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewVLLMRepetition(python, bridge, source string) *VLLMRepetition {
	return &VLLMRepetition{python, bridge, source, make(chan struct{}, 2)}
}
func NewVLLMRepetitionFromEnv() *VLLMRepetition {
	return NewVLLMRepetition(os.Getenv("N07_VLLM_PYTHON"), os.Getenv("N07_VLLM_BRIDGE"), os.Getenv("N07_VLLM_SOURCE"))
}
func (a *VLLMRepetition) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("VLLM_NOT_CONFIGURED")
	}
	for p, want := range vllmSourceFiles {
		if _, e := pinNativeBytes(filepath.Join(a.source, p), want, 1<<20, "VLLM_SOURCE_UNVERIFIED"); e != nil {
			return nil, e
		}
	}
	return pinNativeBytes(a.bridge, vllmBridgeSHA, 65536, "VLLM_BRIDGE_UNVERIFIED")
}
func (a *VLLMRepetition) Configured() bool { _, e := a.verified(); return e == nil }
func expectedVLLM(raw []byte) (VLLMReceipt, error) {
	fail := func() (VLLMReceipt, error) { return VLLMReceipt{}, errors.New("VLLM_INPUT_INVALID") }
	var in VLLMInput
	if len(raw) == 0 || len(raw) > 65536 || strictJSON(raw, &in) != nil || len(in.Tokens) == 0 || len(in.Tokens) > 4096 || in.Min < 1 || in.Max < in.Min || in.Max > 64 || in.Count < 2 || in.Count > 16 {
		return fail()
	}
	var keys map[string]json.RawMessage
	var values []json.RawMessage
	if json.Unmarshal(raw, &keys) != nil || len(keys) != 4 || json.Unmarshal(keys["token_ids"], &values) != nil {
		return fail()
	}
	for i, t := range in.Tokens {
		if t < 0 || t > 2147483647 || bytes.Equal(bytes.TrimSpace(values[i]), []byte("null")) {
			return fail()
		}
	}
	found := false
	n := len(in.Tokens)
	for size := in.Min; size <= in.Max && size*in.Count <= n; size++ {
		same := true
		for i := n - size*in.Count; i < n-size; i++ {
			if in.Tokens[i] != in.Tokens[i+size] {
				same = false
				break
			}
		}
		if same {
			found = true
			break
		}
	}
	sources := map[string]string{}
	for p, v := range vllmSourceFiles {
		sources[p] = v
	}
	return VLLMReceipt{Pin: VLLMSourcePin, SHA: sources, Engine: "vLLM.check_sequence_repetition", Scope: "CALLER_TOKEN_TAIL_REPETITION_ONLY", TokenCount: n, Min: in.Min, Max: in.Max, Count: in.Count, Detected: found}, nil
}
func (a *VLLMRepetition) Audit(ctx context.Context, raw json.RawMessage) (VLLMReceipt, error) {
	var result VLLMReceipt
	if ctx == nil {
		return result, errors.New("VLLM_CONTEXT_REQUIRED")
	}
	expected, e := expectedVLLM(raw)
	if e != nil {
		return result, e
	}
	bridge, e := a.verified()
	if e != nil {
		return result, e
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return result, errors.New("VLLM_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &sglangOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("VLLM_NATIVE_UNCONFIRMED")
	}
	if strictJSON(out.b.Bytes(), &result) != nil || !reflect.DeepEqual(result, expected) {
		return VLLMReceipt{}, errors.New("VLLM_RECEIPT_INVALID")
	}
	return result, nil
}
