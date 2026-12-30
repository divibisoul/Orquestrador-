package supergpu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"time"
)

const PrimeAgentPin = "672085e883c25a8a5f10c77ad8e5d3fb38dd6584"
const primeSourceSHA = "17d98d003f416d441fd548afca524be1938ccba58639c256cbeb00674f7df0ab"
const primeRunnerSHA = "a94a7a17a0bc7cf0aef5a39678d63062c392b7011ed68c0b8f1c734f2b893d59"
const primeLockSHA = "7c7396061312041a236dd272ad39e12fb98d7ab2e485cc4b6176480d80547fc9"
const primeDependencySHA = "c841b55ecdae098c80dcae9cf767f6f8a0c2cdb3416bbef72181df4d0fe73f14"

type primeBuild struct {
	Pin        string `json:"source_pin"`
	Source     string `json:"source_sha256"`
	Runner     string `json:"runner_sha256"`
	Lock       string `json:"cargo_lock_sha256"`
	Version    string `json:"serde_json_version"`
	Checksum   string `json:"serde_json_checksum"`
	Binary     string `json:"binary"`
	BinarySHA  string `json:"binary_sha256"`
	Authorized bool   `json:"execution_authorized"`
	Native     bool   `json:"native_validator_only"`
}
type PrimeArguments struct {
	Operation          string    `json:"operation"`
	Values             []float64 `json:"values"`
	RequireAccelerator bool      `json:"require_accelerator"`
}
type PrimeReceipt struct {
	Arguments            PrimeArguments `json:"canonical_arguments"`
	ExecutionAuthorized  bool           `json:"execution_authorized"`
	NativeToolValidation bool           `json:"native_tool_validation"`
	SourcePin            string         `json:"source_pin"`
	SourceSHA            string         `json:"source_sha256"`
	BinarySHA            string         `json:"binary_sha256"`
	Scope                string         `json:"scope"`
}
type PrimeGuard struct {
	receipt, source string
	slots           chan struct{}
}

func NewPrimeGuard(receipt, source string) *PrimeGuard {
	return &PrimeGuard{receipt, source, make(chan struct{}, 2)}
}
func NewPrimeGuardFromEnv() *PrimeGuard {
	return NewPrimeGuard(os.Getenv("N07_PRIME_BUILD_RECEIPT"), os.Getenv("N07_PRIME_SOURCE"))
}
func (a *PrimeGuard) verified() (primeBuild, []byte, error) {
	var r primeBuild
	fail := func() (primeBuild, []byte, error) { return primeBuild{}, nil, errors.New("PRIME_BUILD_UNVERIFIED") }
	if a == nil || !filepath.IsAbs(a.receipt) || !filepath.IsAbs(a.source) {
		return fail()
	}
	f, e := os.Open(a.receipt)
	if e != nil {
		return fail()
	}
	defer f.Close()
	stat, e := f.Stat()
	if e != nil || !stat.Mode().IsRegular() || stat.Size() > 16384 {
		return fail()
	}
	raw, e := io.ReadAll(io.LimitReader(f, 16385))
	if e != nil || len(raw) > 16384 || json.Unmarshal(raw, &r) != nil {
		return fail()
	}
	if r.Pin != PrimeAgentPin || r.Source != primeSourceSHA || r.Runner != primeRunnerSHA || r.Lock != primeLockSHA || r.Version != "1.0.151" || r.Checksum != primeDependencySHA || r.Authorized || !r.Native || !filepath.IsAbs(r.Binary) || len(r.BinarySHA) != 64 {
		return fail()
	}
	if _, e = pinNativeBytes(filepath.Join(a.source, "crates/pa-agent/src/validation.rs"), primeSourceSHA, 1<<20, "PRIME_SOURCE_UNVERIFIED"); e != nil {
		return fail()
	}
	b, e := pinNativeBytes(r.Binary, r.BinarySHA, 32<<20, "PRIME_BINARY_UNVERIFIED")
	if e != nil {
		return fail()
	}
	return r, b, nil
}
func (a *PrimeGuard) Configured() bool { _, _, e := a.verified(); return e == nil }
func strictJSON(raw []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	d.DisallowUnknownFields()
	if e := d.Decode(v); e != nil {
		return e
	}
	var x any
	if d.Decode(&x) != io.EOF {
		return errors.New("PRIME_TRAILING_JSON")
	}
	return nil
}
func independentPrime(raw []byte) (PrimeArguments, error) {
	fail := func() (PrimeArguments, error) { return PrimeArguments{}, errors.New("PRIME_TOOL_ARGUMENTS_INVALID") }
	var request struct {
		Capability string                     `json:"capability"`
		Arguments  map[string]json.RawMessage `json:"arguments"`
	}
	if len(raw) > 16384 || strictJSON(raw, &request) != nil || request.Capability != "mesh.supergpu.execute@1.0.0" || len(request.Arguments) != 3 {
		return fail()
	}
	var args PrimeArguments
	if json.Unmarshal(request.Arguments["operation"], &args.Operation) != nil || args.Operation != "square" || json.Unmarshal(request.Arguments["values"], &args.Values) != nil || len(args.Values) == 0 || len(args.Values) > 64 {
		return fail()
	}
	// json.Unmarshal null into float64 silently yields zero, so enforce JSON numbers independently.
	var vals []json.RawMessage
	if json.Unmarshal(request.Arguments["values"], &vals) != nil {
		return fail()
	}
	for i, v := range args.Values {
		if string(vals[i]) == "null" || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e6 {
			return fail()
		}
	}
	b := request.Arguments["require_accelerator"]
	if string(b) != "false" {
		var str string
		if json.Unmarshal(b, &str) != nil || strings.ToLower(strings.TrimSpace(str)) != "false" {
			return fail()
		}
	}
	return args, nil
}
func (a *PrimeGuard) Audit(ctx context.Context, raw json.RawMessage) (PrimeReceipt, error) {
	var result PrimeReceipt
	if ctx == nil {
		return result, errors.New("PRIME_CONTEXT_REQUIRED")
	}
	// Native validation is performed for all bounded inputs; independent check follows.
	if len(raw) == 0 || len(raw) > 16384 {
		return result, errors.New("PRIME_INPUT_BOUND")
	}
	build, binary, e := a.verified()
	if e != nil {
		return result, e
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return result, errors.New("PRIME_BUSY")
	}
	tmp, e := os.MkdirTemp("", "prime-verified-")
	if e != nil {
		return result, errors.New("PRIME_EXEC_UNAVAILABLE")
	}
	defer os.RemoveAll(tmp)
	p := filepath.Join(tmp, "validator")
	if os.WriteFile(p, binary, 0700) != nil {
		return result, errors.New("PRIME_EXEC_UNAVAILABLE")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, p)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &sglangOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("PRIME_TOOL_ARGUMENTS_INVALID")
	}
	expected, e := independentPrime(raw)
	if e != nil {
		return result, e
	}
	if strictJSON(out.b.Bytes(), &result) != nil || result.ExecutionAuthorized || !result.NativeToolValidation || !reflect.DeepEqual(result.Arguments, expected) || result.SourcePin != "" || result.SourceSHA != "" || result.BinarySHA != "" || result.Scope != "" {
		return PrimeReceipt{}, errors.New("PRIME_RECEIPT_INVALID")
	}
	result.SourcePin = PrimeAgentPin
	result.SourceSHA = primeSourceSHA
	result.BinarySHA = build.BinarySHA
	result.Scope = "NATIVE_FIXED_CPU_ARGUMENT_VALIDATION_NOT_EXECUTION_AUTHORIZATION"
	return result, nil
}
