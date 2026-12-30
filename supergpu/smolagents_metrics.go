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

const SmolMetricsPin = "c30b115286e000e98711fae5e85993547b73d826"
const smolMetricsSource = "src/smolagents/monitoring.py"
const smolMetricsSHA = "bce3de91526054e0f6f0b795ecca4e374dac5166aa66514d3b621ac4394659fa"
const smolMetricsBridgeSHA = "632286e0ab6192a57ce8e06b655546cdba316a575ba75c8d5406ee5637300ccf"

type SmolMetricsReceipt struct {
	Pin                string `json:"source_pin"`
	SHA                string `json:"source_sha256"`
	Engine             string `json:"native_engine"`
	Scope              string `json:"scope"`
	InputTokens        int    `json:"input_tokens"`
	OutputTokens       int    `json:"output_tokens"`
	TotalTokens        int    `json:"total_tokens"`
	StepCount          int    `json:"step_count"`
	DurationMS         []int  `json:"duration_ms"`
	TotalDurationMS    int    `json:"total_duration_ms"`
	UnreportedSteps    int    `json:"unreported_steps"`
	LoggedSteps        int    `json:"logged_steps"`
	ProviderCalled     bool   `json:"provider_called"`
	ModelUsageAttested bool   `json:"model_usage_attested"`
	Persisted          bool   `json:"persisted"`
	ResetVerified      bool   `json:"reset_verified"`
}
type SmolMetrics struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewSmolMetrics(python, bridge, source string) *SmolMetrics {
	return &SmolMetrics{python, bridge, source, make(chan struct{}, 2)}
}
func NewSmolMetricsFromEnv() *SmolMetrics {
	return NewSmolMetrics(os.Getenv("N07_SMOL_METRICS_PYTHON"), os.Getenv("N07_SMOL_METRICS_BRIDGE"), os.Getenv("N07_SMOL_METRICS_SOURCE"))
}
func (a *SmolMetrics) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("SMOL_METRICS_NOT_CONFIGURED")
	}
	if _, e := pinNativeBytes(filepath.Join(a.source, smolMetricsSource), smolMetricsSHA, 1<<20, "SMOL_METRICS_SOURCE_UNVERIFIED"); e != nil {
		return nil, e
	}
	return pinNativeBytes(a.bridge, smolMetricsBridgeSHA, 65536, "SMOL_METRICS_BRIDGE_UNVERIFIED")
}
func (a *SmolMetrics) Configured() bool { _, e := a.verified(); return e == nil }
func expectedSmol(raw []byte) (SmolMetricsReceipt, error) {
	fail := func() (SmolMetricsReceipt, error) {
		return SmolMetricsReceipt{}, errors.New("SMOL_METRICS_INPUT_INVALID")
	}
	var in struct {
		Steps []struct {
			Duration *int            `json:"duration_ms"`
			Usage    json.RawMessage `json:"token_usage"`
		} `json:"steps"`
	}
	if len(raw) == 0 || len(raw) > 32768 || strictJSON(raw, &in) != nil || len(in.Steps) == 0 || len(in.Steps) > 64 {
		return fail()
	}
	r := SmolMetricsReceipt{Pin: SmolMetricsPin, SHA: smolMetricsSHA, Engine: "smolagents.Monitor.update_metrics+TokenUsage+Timing", Scope: "CALLER_REPORTED_STEP_METRICS_ONLY", StepCount: len(in.Steps), LoggedSteps: len(in.Steps), DurationMS: []int{}, ResetVerified: true}
	for _, s := range in.Steps {
		if s.Duration == nil || *s.Duration < 0 || *s.Duration > 120000 || len(s.Usage) == 0 {
			return fail()
		}
		r.DurationMS = append(r.DurationMS, *s.Duration)
		r.TotalDurationMS += *s.Duration
		if bytes.Equal(bytes.TrimSpace(s.Usage), []byte("null")) {
			r.UnreportedSteps++
			continue
		}
		var u struct {
			Input  *int `json:"input_tokens"`
			Output *int `json:"output_tokens"`
		}
		if strictJSON(s.Usage, &u) != nil || u.Input == nil || u.Output == nil || *u.Input < 0 || *u.Input > 1000000 || *u.Output < 0 || *u.Output > 1000000 {
			return fail()
		}
		r.InputTokens += *u.Input
		r.OutputTokens += *u.Output
	}
	r.TotalTokens = r.InputTokens + r.OutputTokens
	return r, nil
}
func (a *SmolMetrics) Audit(ctx context.Context, raw json.RawMessage) (SmolMetricsReceipt, error) {
	var result SmolMetricsReceipt
	if ctx == nil {
		return result, errors.New("SMOL_METRICS_CONTEXT_REQUIRED")
	}
	expected, e := expectedSmol(raw)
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
		return result, errors.New("SMOL_METRICS_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &nativeBoundedOutput{limit: 8192}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("SMOL_METRICS_NATIVE_UNCONFIRMED")
	}
	if strictJSON(out.b.Bytes(), &result) != nil || !reflect.DeepEqual(result, expected) {
		return SmolMetricsReceipt{}, errors.New("SMOL_METRICS_RECEIPT_INVALID")
	}
	return result, nil
}
