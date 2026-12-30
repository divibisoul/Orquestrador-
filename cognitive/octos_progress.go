package cognitive

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const octosPin = "26a916be14dee49bcc48fbc048947d018c7de6ba"
const octosSourceSHA = "cafd649212280b5dbf6551226b68350e21d924d771b41c38ecb25d784999568a"
const octosMax = 64

// Exact reviewed historical native artifact, built from the pinned Rust source.
// A different build must undergo a new review; a configured arbitrary digest is not authority.
const octosBinarySHA = "8c4a2df1f19002c4cc6ce492c30b8ee688ea94477a554ddef84a15d9af420297"

type octosAudit struct {
	bin, digest string
	slots       chan struct{}
}
type octosRecord struct {
	Tool   string `json:"tool"`
	Args   string `json:"args"`
	Result string `json:"result"`
}
type octosTracker struct {
	audit *octosAudit
	key   []byte
	rows  []octosRecord
	count int
	prior map[string]bool
}
type OctosProgress struct {
	Status             string `json:"status"`
	SourcePin          string `json:"source_pin"`
	SourceSHA256       string `json:"source_sha256"`
	Observations       int    `json:"observations"`
	ResponseID         string `json:"response_id,omitempty"`
	NativeBinarySHA256 string `json:"native_binary_sha256,omitempty"`
}

func octosFromEnv() *octosAudit {
	bin, digest := os.Getenv("N07_OCTOS_PROGRESS_BIN"), os.Getenv("N07_OCTOS_PROGRESS_SHA256")
	if bin == "" && digest == "" {
		return nil
	}
	return &octosAudit{bin, digest, make(chan struct{}, 2)}
}
func (a *octosAudit) newTracker() *octosTracker {
	if a == nil {
		return nil
	}
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		key = nil
	}
	return &octosTracker{audit: a, key: key, prior: map[string]bool{}}
}

// Open and hash the exact reviewed executable, then execute that descriptor on
// Linux rather than reopen a caller-controlled path after the check. Unsupported
// platforms retain successful owner behavior and report UNCONFIRMED.
func (a *octosAudit) verifiedBinary() *os.File {
	if runtime.GOOS != "linux" || !filepath.IsAbs(a.bin) || !hmac.Equal([]byte(strings.ToLower(a.digest)), []byte(octosBinarySHA)) {
		return nil
	}
	stat, err := os.Lstat(a.bin)
	if err != nil || !stat.Mode().IsRegular() || stat.Size() > 64<<20 {
		return nil
	}
	f, err := os.Open(a.bin)
	if err != nil {
		return nil
	}
	actual, err := f.Stat()
	if err != nil || !actual.Mode().IsRegular() || !os.SameFile(stat, actual) || actual.Size() > 64<<20 {
		f.Close()
		return nil
	}
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, (64<<20)+1))
	if err != nil || n > 64<<20 || !hmac.Equal([]byte(hex.EncodeToString(h.Sum(nil))), []byte(octosBinarySHA)) {
		f.Close()
		return nil
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		f.Close()
		return nil
	}
	return f
}

type octosLimitedOutput struct{ buffer bytes.Buffer }

func (o *octosLimitedOutput) Write(p []byte) (int, error) {
	if len(p) > 8192-o.buffer.Len() {
		return 0, errors.New("octos output exceeds bound")
	}
	return o.buffer.Write(p)
}
func digestOctos(key []byte, v any) (string, bool) {
	data, err := json.Marshal(v)
	if err != nil || len(data) > 1<<20 {
		return "", false
	}
	h := hmac.New(sha256.New, key)
	h.Write(data)
	return hex.EncodeToString(h.Sum(nil)), true
}
func (t *octosTracker) observe(ctx context.Context, step Step, obs Observation, value map[string]any) *OctosProgress {
	if t == nil {
		return nil
	}
	p := &OctosProgress{Status: "NOT_OBSERVABLE", SourcePin: octosPin, SourceSHA256: octosSourceSHA, Observations: t.count}
	// Only the actual N06 read-only contracts whose payload semantics are known.
	// Do not infer no-progress from failed, unconfirmed or effectful calls.
	if !obs.OK || obs.Peer != "N06" || (step.Capability != "support.context.rank@1.0.0" && step.Capability != "support.context") {
		t.rows = nil
		return p
	}
	payload, ok := value["payload"].(map[string]any)
	id, _ := value["id"].(string)
	if !ok || id == "" || len(id) > 128 || value["kind"] != "response" || value["source"] != "N06" || value["target"] != "N07" || value["correlationId"] != step.CorrelationID || value["capability"] != step.Capability || t.prior[id] {
		t.rows = nil
		return p
	}
	if step.Capability == "support.context.rank@1.0.0" && (payload["status"] != "VERIFIED" || payload["readOnly"] != true) {
		t.rows = nil
		return p
	}
	p.ResponseID = id
	if t.count >= octosMax {
		p.Status = "BOUND_REACHED"
		return p
	}
	t.count++
	p.Observations = t.count
	t.prior[id] = true
	if len(t.key) != 32 {
		p.Status = "UNCONFIRMED"
		t.rows = nil
		return p
	}
	args, okA := digestOctos(t.key, step.Payload)
	result, okR := digestOctos(t.key, payload)
	if !okA || !okR {
		p.Status = "UNCONFIRMED"
		t.rows = nil
		return p
	}
	t.rows = append(t.rows, octosRecord{obs.Peer + ":" + step.Capability, args, result})
	p.Status = "UNCONFIRMED"
	select {
	case t.audit.slots <- struct{}{}:
		defer func() { <-t.audit.slots }()
	default:
		t.rows = nil
		return p
	}
	binary := t.audit.verifiedBinary()
	if binary == nil {
		t.rows = nil
		return p
	}
	defer binary.Close()
	raw, _ := json.Marshal(t.rows)
	c, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(c, "/proc/self/fd/3")
	cmd.ExtraFiles = []*os.File{binary}
	cmd.Env = []string{}
	cmd.Stdin = bytes.NewReader(raw)
	var output octosLimitedOutput
	cmd.Stdout = &output
	if err := cmd.Run(); err != nil {
		t.rows = nil
		return p
	}
	var proof struct {
		SourcePin string `json:"source_pin"`
		Hints     []bool `json:"hints"`
	}
	if json.Unmarshal(output.buffer.Bytes(), &proof) != nil || proof.SourcePin != octosPin || len(proof.Hints) != len(t.rows) {
		t.rows = nil
		return p
	}
	p.NativeBinarySHA256 = octosBinarySHA
	p.Status = "NO_REPETITION_SIGNAL"
	if proof.Hints[len(proof.Hints)-1] {
		p.Status = "REPEATED_RESULT_REVIEW"
	}
	return p
}
