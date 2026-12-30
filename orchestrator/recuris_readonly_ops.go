package orchestrator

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
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const recurisOperation = "grce.recuris.assess@1.0.0"
const recurisRunnerSHA = "1708e0b88ff1c2441d82153fcf8248ca61c6b455d50dc0cc058c1ab5ac79e79d"
const recurisSourcePin = "7d3745ab787b1206ccd981cb1511100476097266"
const recurisGateBlob = "eba16d24d753a524adac3758758ce7f6efe642cb"
const recurisGateSHA = "f864018a37c9466a9697f7df2e77ec13d9cbc624eab85caa4da03ccf1a6a29a6"
const recurisScope = "ASSESSMENT_ONLY_NOT_GRCE_FULL_EXECUTION_OR_SARA_AUTHORIZATION"
const recurisInputMax = 256 << 10
const recurisOutputMax = 512 << 10

// Only fixed reviewed runner bytes and its pinned original gate can execute.
// The caller's JSON is data, never a code path or module. No GRF state is
// fabricated: the historical functions are re-used behind the native Engine.
const recurisBootstrap = `
import hashlib, json, pathlib, sys, types
try:
    runner = pathlib.Path(sys.argv[1])
    with runner.open('rb') as f:
        body=f.read(32769)
    if len(body)>32768 or hashlib.sha256(body).hexdigest()!='1708e0b88ff1c2441d82153fcf8248ca61c6b455d50dc0cc058c1ab5ac79e79d':
        raise ValueError('RUNNER_DIGEST_MISMATCH')
    name='_soul_verified_recuris_runner'
    module=types.ModuleType(name)
    module.__file__=str(runner)
    sys.modules[name]=module
    exec(compile(body,str(runner),'exec'),module.__dict__)
    raw=sys.stdin.buffer.read(262145)
    if not raw or len(raw)>262144: raise ValueError('INPUT_LIMIT')
    evaluation=module.parse(raw)
    left,right=module.validate_evaluation(evaluation)
    allids=[evaluation['evaluation_id'],evaluation['failure_id'],*left,*evaluation.get('unpaired_candidate_only',[]),*evaluation.get('unpaired_baseline_only',[])]
    if any(any(ord(c)<32 or ord(c)==127 for c in item) for item in allids): raise ValueError('CONTROL_ID')
    if set(evaluation.get('unpaired_candidate_only',[])) & set(evaluation.get('unpaired_baseline_only',[])): raise ValueError('UNPAIRED_OVERLAP')
    # Additional SHA256 verification of exact known gate. Original loader
    # verifies checkout HEAD and executes only the bytes matching its Git blob.
    root=pathlib.Path(sys.argv[2]).resolve(strict=True)
    gate_path=(root/module.GATE_PATH).resolve(strict=True)
    if not gate_path.is_relative_to(root): raise ValueError('SOURCE_PATH_ESCAPE')
    with gate_path.open('rb') as f: gate_bytes=f.read(65537)
    if len(gate_bytes)>65536 or hashlib.sha256(gate_bytes).hexdigest()!='f864018a37c9466a9697f7df2e77ec13d9cbc624eab85caa4da03ccf1a6a29a6':raise ValueError('SOURCE_SHA256_MISMATCH')
    actual=module.assess(evaluation,module.load_verified_gate())
    output=module.canonical({'assessment':actual,'original_input_sha256':hashlib.sha256(raw).hexdigest()})
    if len(output)>524288: raise ValueError('OUTPUT_LIMIT')
    sys.stdout.buffer.write(output+b'\n')
except Exception as error:
    # Never return raw input, stack traces, or private data.
    print('RECURIS_ASSESSMENT_BLOCKED:'+type(error).__name__,file=sys.stderr)
    sys.exit(2)
`

type RecurisReadOnly struct {
	runner, source string
	slot           chan struct{}
}

func fileDigestBounded(path string, max int64) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() > max {
		return "", errors.New("RECURIS_SOURCE_UNAVAILABLE")
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, max+1))
	if err != nil || n > max {
		return "", errors.New("RECURIS_SOURCE_LIMIT")
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func NewRecurisReadOnlyFromEnv() (*RecurisReadOnly, error) {
	if os.Getenv("N07_RECURIS_ASSESSMENT") != "1" {
		return nil, nil
	}
	python, runner, source := os.Getenv("N07_RECURIS_PYTHON"), os.Getenv("N07_RECURIS_RUNNER"), os.Getenv("N07_RECURIS_SOURCE_ROOT")
	if !filepath.IsAbs(python) || !filepath.IsAbs(runner) || !filepath.IsAbs(source) {
		return nil, errors.New("RECURIS_ABSOLUTE_PATH_REQUIRED")
	}
	configured, err := filepath.EvalSymlinks(python)
	if err != nil {
		return nil, errors.New("RECURIS_SYSTEM_PYTHON_REQUIRED")
	}
	trusted, err := filepath.EvalSymlinks("/usr/bin/python3")
	if err != nil || configured != trusted {
		return nil, errors.New("RECURIS_SYSTEM_PYTHON_REQUIRED")
	}
	r := &RecurisReadOnly{runner: runner, source: source, slot: make(chan struct{}, 1)}
	if err = r.validate(); err != nil {
		return nil, err
	}
	return r, nil
}
func (r *RecurisReadOnly) validate() error {
	d, err := fileDigestBounded(r.runner, 32768)
	if err != nil || d != recurisRunnerSHA {
		return errors.New("RECURIS_RUNNER_DIGEST_MISMATCH")
	}
	d, err = fileDigestBounded(filepath.Join(r.source, "src/recuris/metaagent/gates.py"), 65536)
	if err != nil || d != recurisGateSHA {
		return errors.New("RECURIS_GATE_DIGEST_MISMATCH")
	}
	return nil
}

type recurisLimitedOutput struct{ b bytes.Buffer }

func (o *recurisLimitedOutput) Write(p []byte) (int, error) {
	if len(p) > recurisOutputMax-o.b.Len() {
		return 0, errors.New("RECURIS_OUTPUT_LIMIT")
	}
	return o.b.Write(p)
}
func shaRecuris(raw []byte) string { h := sha256.Sum256(raw); return hex.EncodeToString(h[:]) }
func (r *RecurisReadOnly) assess(ctx context.Context, raw string) (map[string]any, error) {
	if strings.TrimSpace(raw) == "" || len(raw) > recurisInputMax || !json.Valid([]byte(raw)) {
		return nil, errors.New("RECURIS_EVALUATION_JSON_REQUIRED_OR_INVALID")
	}
	select {
	case r.slot <- struct{}{}:
		defer func() { <-r.slot }()
	default:
		return nil, errors.New("RECURIS_ASSESSMENT_BUSY")
	}
	if err := r.validate(); err != nil {
		return nil, err
	}
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "/usr/bin/python3", "-I", "-B", "-c", recurisBootstrap, r.runner, r.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "SOUL_RECURIS_SOURCE_ROOT=" + r.source}
	cmd.Stdin = strings.NewReader(raw)
	var out recurisLimitedOutput
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		if c.Err() != nil {
			return nil, c.Err()
		}
		return nil, errors.New("RECURIS_ASSESSMENT_BLOCKED")
	}
	var envelope struct {
		Assessment          map[string]any `json:"assessment"`
		OriginalInputSHA256 string         `json:"original_input_sha256"`
	}
	if err := json.Unmarshal(out.b.Bytes(), &envelope); err != nil || envelope.OriginalInputSHA256 != shaRecuris([]byte(raw)) {
		return nil, errors.New("RECURIS_READONLY_RECEIPT_INVALID")
	}
	a := envelope.Assessment
	if a["contract_id"] != "soul.recuris.assessment/1" || a["source_revision"] != recurisSourcePin || a["source_gate_blob"] != recurisGateBlob || a["gate_executed"] != true || a["promotion_allowed"] != false || a["memory_mutated"] != false || a["neural_mutated"] != false || a["rule_mutated"] != false || a["owner"] != "N06" || a["coordination"] != "N07" || a["independent_governance"] != "SARA" || a["evidence_status"] != "DECLARED_REFERENCES_NOT_INDEPENDENTLY_ATTESTED" {
		return nil, errors.New("RECURIS_READONLY_RECEIPT_INVALID")
	}
	if _, ok := a["verdict"].(map[string]any); !ok {
		return nil, errors.New("RECURIS_READONLY_RECEIPT_INVALID")
	}
	return map[string]any{"assessment": a, "original_input_sha256": envelope.OriginalInputSHA256, "original_input_preserved": true, "runner_sha256": recurisRunnerSHA, "source_gate_sha256": recurisGateSHA, "scope": recurisScope, "grf_state_constructed": false, "full_grce_executed": false, "sara_authorization_observed": false}, nil
}

// Register in the existing N07 Engine only; no new executor, feedback or authority.
func RegisterRecurisReadOnlyAssessment(e *Engine, r *RecurisReadOnly) error {
	if r == nil {
		return nil
	}
	if e == nil {
		return errors.New("RECURIS_EXISTING_ENGINE_REQUIRED")
	}
	return e.Register(recurisOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		result := protocol.Result{Source: "N07.GRCE", Target: m.Source, Status: "blocked", Metadata: map[string]string{"epistemic_state": "BLOCKED", "promotion_allowed": "false"}}
		if len(m.Payload) != 0 {
			return result, errors.New("RECURIS_RAW_JSON_ONLY")
		}
		receipt, err := r.assess(ctx, m.Metadata["recuris_evaluation_json"])
		if err != nil {
			return result, err
		}
		raw, err := json.Marshal(receipt)
		if err != nil {
			return result, err
		}
		result.Status = "ok"
		result.Metadata["epistemic_state"] = "PROJECTED"
		result.Metadata["assessment_json"] = string(raw)
		return result, nil
	})
}
