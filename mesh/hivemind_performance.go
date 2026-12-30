package mesh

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
	"sort"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

const hivemindPerformancePin = "4bd43b77895019b20d18d81d0d0c1a5ab9a10847"
const hivemindPerformanceSHA = "f4997b6c8c424b3c29a68b0a797e339b60a3c80e66ee6c80409cc8acb3e03ad9"
const hivemindWindow = 32

type peerPerfWindow struct {
	samples                         []int64
	authenticated, failed, excluded uint64
}

func (p *PeerClient) observeAuthenticatedPerformance(nucleus string, elapsed time.Duration, success bool) {
	p.performanceMu.Lock()
	defer p.performanceMu.Unlock()
	if nucleus != "N01" && nucleus != "N02" && nucleus != "N03" && nucleus != "N04" && nucleus != "N05" && nucleus != "N06" {
		return
	}
	if p.performance == nil {
		p.performance = map[string]peerPerfWindow{}
	}
	w := p.performance[nucleus]
	if !success {
		w.failed++
		p.performance[nucleus] = w
		return
	}
	w.authenticated++
	if elapsed <= 0 || elapsed > 30*time.Second {
		w.excluded++
		p.performance[nucleus] = w
		return
	}
	if len(w.samples) >= hivemindWindow {
		copy(w.samples, w.samples[1:])
		w.samples = w.samples[:hivemindWindow-1]
	}
	w.samples = append(w.samples, elapsed.Nanoseconds())
	p.performance[nucleus] = w
}
func (p *PeerClient) performanceSnapshot() map[string]peerPerfWindow {
	p.performanceMu.Lock()
	defer p.performanceMu.Unlock()
	out := map[string]peerPerfWindow{}
	for k, v := range p.performance {
		v.samples = append([]int64(nil), v.samples...)
		out[k] = v
	}
	return out
}

type HivemindPerformance struct {
	python, bridge, digest, source string
	slots                          chan struct{}
}

func NewHivemindPerformanceFromEnv() *HivemindPerformance {
	return &HivemindPerformance{python: os.Getenv("N07_HIVEMIND_PYTHON"), bridge: os.Getenv("N07_HIVEMIND_BRIDGE"), digest: os.Getenv("N07_HIVEMIND_BRIDGE_SHA256"), source: os.Getenv("N07_HIVEMIND_SOURCE"), slots: make(chan struct{}, 2)}
}
func (h *HivemindPerformance) trustedBridge() ([]byte, bool) {
	if h == nil || !filepath.IsAbs(h.python) || !filepath.IsAbs(h.bridge) || !filepath.IsAbs(h.source) || len(h.digest) != 64 {
		return nil, false
	}
	f, err := os.Open(h.bridge)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 64*1024 {
		return nil, false
	}
	b, err := io.ReadAll(io.LimitReader(f, 64*1024+1))
	if err != nil || len(b) > 64*1024 {
		return nil, false
	}
	sum := sha256.Sum256(b)
	return b, hex.EncodeToString(sum[:]) == strings.ToLower(h.digest)
}
func (h *HivemindPerformance) Configured() bool { _, ok := h.trustedBridge(); return ok }

type hivemindBoundedOutput struct{ b bytes.Buffer }

func (o *hivemindBoundedOutput) Write(p []byte) (int, error) {
	if len(p) > 8192-o.b.Len() {
		return 0, errors.New("HIVEMIND_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}

type hivemindRow struct {
	Peer    string  `json:"peer"`
	Count   int     `json:"sample_count"`
	Latency float64 `json:"estimated_seconds_per_authenticated_response"`
	Rate    float64 `json:"reciprocal_latency_estimate_per_second"`
}
type hivemindNativeReceipt struct {
	Pin     string        `json:"source_pin"`
	SHA     string        `json:"source_sha256"`
	Engine  string        `json:"native_engine"`
	Scope   string        `json:"scope"`
	Alpha   float64       `json:"alpha"`
	Rows    []hivemindRow `json:"rows"`
	Changed *bool         `json:"route_policy_changed"`
}

func (h *HivemindPerformance) Audit(ctx context.Context, observed map[string]peerPerfWindow) (map[string]any, error) {
	report := map[string]any{"source_pin": hivemindPerformancePin, "source_sha256": hivemindPerformanceSHA, "scope": "AUTHENTICATED_MESH_RESPONSE_LATENCY_NOT_REAL_THROUGHPUT_OR_TRAINING", "route_policy_changed": false, "status": "UNCONFIRMED"}
	keys := make([]string, 0, len(observed))
	for k := range observed {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	input := map[string][]int64{}
	counts := []map[string]any{}
	for _, k := range keys {
		w := observed[k]
		if len(w.samples) > 0 {
			input[k] = w.samples
		}
		counts = append(counts, map[string]any{"peer": k, "sample_count": len(w.samples), "authenticated_responses": w.authenticated, "failed_attempts": w.failed, "out_of_bound_samples": w.excluded, "window_limit": hivemindWindow})
	}
	report["observations"] = counts
	if len(input) == 0 {
		report["status"] = "NO_OBSERVATIONS"
		return report, nil
	}
	bridge, ok := h.trustedBridge()
	if !ok {
		return report, errors.New("HIVEMIND_BRIDGE_UNVERIFIED")
	}
	select {
	case h.slots <- struct{}{}:
		defer func() { <-h.slots }()
	default:
		return report, errors.New("HIVEMIND_BUSY")
	}
	raw, err := json.Marshal(input)
	if err != nil || len(raw) > 65536 {
		return report, errors.New("HIVEMIND_INPUT_BOUND")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, h.python, "-I", "-B", "-c", string(bridge), h.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &hivemindBoundedOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return report, errors.New("HIVEMIND_EXECUTION_UNCONFIRMED")
	}
	var native hivemindNativeReceipt
	if json.Unmarshal(out.b.Bytes(), &native) != nil || native.Pin != hivemindPerformancePin || native.SHA != hivemindPerformanceSHA || native.Engine != "Hivemind.PerformanceEMA.update" || native.Alpha != .1 || native.Changed == nil || *native.Changed || len(native.Rows) != len(input) || native.Scope != report["scope"] {
		return report, errors.New("HIVEMIND_RECEIPT_INVALID")
	}
	seen := map[string]bool{}
	for _, row := range native.Rows {
		samples, ok := input[row.Peer]
		if !ok || seen[row.Peer] || row.Count != len(samples) || math.IsNaN(row.Latency) || math.IsInf(row.Latency, 0) || math.IsNaN(row.Rate) || math.IsInf(row.Rate, 0) || row.Latency <= 0 || row.Rate <= 0 {
			return report, errors.New("HIVEMIND_RECEIPT_INVALID")
		}
		seen[row.Peer] = true
		// Independently compare native numerical result; do not substitute our
		// implementation or fabricate a positive receipt if the source is absent.
		ema := 0.0
		for _, ns := range samples {
			ema = .1*float64(ns)/1e9 + .9*ema
		}
		expected := ema / (1 - math.Pow(.9, float64(len(samples))))
		if math.Abs(row.Latency-expected) > 1e-9*math.Max(expected, 1e-9) || math.Abs(row.Rate*row.Latency-1) > 1e-9 {
			return report, errors.New("HIVEMIND_NUMERIC_RECEIPT_MISMATCH")
		}
	}
	report["status"] = "VERIFIED_NATIVE_OBSERVATION"
	report["native_engine"] = native.Engine
	report["alpha"] = native.Alpha
	report["rows"] = native.Rows
	return report, nil
}
func RegisterHivemindPerformance(e *orchestrator.Engine, p *PeerClient, h *HivemindPerformance) error {
	if !h.Configured() {
		return nil
	}
	return e.Register("mesh.peer.performance.audit@1.0.0", func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		report, err := h.Audit(ctx, p.performanceSnapshot())
		raw, _ := json.Marshal(report)
		result := protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.hivemind", Target: m.Source, Status: "ok", Metadata: map[string]string{"hivemind_performance_json": string(raw), "native_owner": "N07", "scope": "READ_ONLY_MESH_OBSERVATIONS"}}
		if err != nil {
			result.Status = "blocked"
			result.Error = err.Error()
		}
		return result, err
	})
}
