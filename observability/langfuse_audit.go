package observability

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
	"strconv"
	"strings"
	"time"
)

const LangfuseSourcePin = "f75c661dbe8c6b85523c81486b39e8403ac2c141"
const LangfuseSourceSHA256 = "99eff9a6b40968beaf79507610941b133f7f67e96ee62d1f937625e957d3d3d9"
const LangfuseBridgeSHA256 = "6319177e6707eae125a8c0466f3ba8c8833037c666b686e37e52b6a2b46a7e9a"
const langfuseMaxRecords = 256
const langfuseMaxWire = 1_000_000

// F-LANGFUSE: canonical N07 trace identity/history is never overwritten.
// P: reciprocal validation derives only export-compatible metadata;
// L: strict OTLP identity/chronology separate from upstream shape checks.
// R: bounded opt-in read-only audit, no external export or duplicate storage.
type LangfuseAudit struct {
	node, bridge, digest string
	slots                chan struct{}
}
type LangfuseNativeProof struct {
	TotalSpanCount           int            `json:"totalSpanCount"`
	InvalidSpanCount         int            `json:"invalidSpanCount"`
	MalformedCollectionCount int            `json:"malformedCollectionCount"`
	ReasonCounts             map[string]int `json:"reasonCounts"`
	Reasons                  []string       `json:"reasons"`
	ScopeNames               []string       `json:"scopeNames"`
}
type LangfuseAuditReport struct {
	Status           string               `json:"status"`
	SourcePin        string               `json:"source_pin"`
	SourceSHA256     string               `json:"source_sha256"`
	Scope            string               `json:"scope"`
	RecorderCount    int                  `json:"recorder_count"`
	ObservedCount    int                  `json:"observed_count"`
	OmittedCount     int                  `json:"omitted_count"`
	StrictRejected   int                  `json:"strict_rejected"`
	StrictReasons    map[string]int       `json:"strict_reasons,omitempty"`
	ProjectedCount   int                  `json:"projected_count"`
	ProjectionSHA256 string               `json:"projection_sha256,omitempty"`
	Native           *LangfuseNativeProof `json:"native_shape_proof,omitempty"`
}

func NewLangfuseAuditFromEnv() (*LangfuseAudit, error) {
	node, bridge, digest := os.Getenv("N07_LANGFUSE_NODE"), os.Getenv("N07_LANGFUSE_BRIDGE"), os.Getenv("N07_LANGFUSE_BRIDGE_SHA256")
	if node == "" && bridge == "" && digest == "" {
		return nil, nil
	}
	return NewLangfuseAudit(node, bridge, digest)
}
func NewLangfuseAudit(node, bridge, digest string) (*LangfuseAudit, error) {
	if !filepath.IsAbs(node) || !filepath.IsAbs(bridge) || len(digest) != 64 {
		return nil, errors.New("Langfuse audit requires trusted absolute Node, bridge and SHA256")
	}
	ni, err := os.Stat(node)
	if err != nil || !ni.Mode().IsRegular() || ni.Mode().Perm()&0111 == 0 {
		return nil, errors.New("Langfuse Node unavailable")
	}
	digest = strings.ToLower(digest)
	if _, err = verifiedLangfuseBridge(bridge, digest); err != nil {
		return nil, err
	}
	return &LangfuseAudit{node: node, bridge: bridge, digest: digest, slots: make(chan struct{}, 2)}, nil
}

// Only the exact reviewed bridge is executable, not arbitrary bytes approved
// merely by changing an environment hash. Reading once avoids hash/path race.
func verifiedLangfuseBridge(path, digest string) ([]byte, error) {
	if digest != LangfuseBridgeSHA256 {
		return nil, errors.New("Langfuse bridge pin mismatch")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("Langfuse bridge unavailable")
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 32768 {
		return nil, errors.New("Langfuse bridge invalid")
	}
	raw, err := io.ReadAll(io.LimitReader(f, 32769))
	if err != nil || len(raw) > 32768 {
		return nil, errors.New("Langfuse bridge unreadable")
	}
	h := sha256.Sum256(raw)
	if hex.EncodeToString(h[:]) != digest {
		return nil, errors.New("Langfuse bridge digest mismatch")
	}
	return raw, nil
}
func strictHexID(raw string, length int) (string, bool) {
	if len(raw) != length {
		return "", false
	}
	b, err := hex.DecodeString(raw)
	if err != nil {
		return "", false
	}
	nonzero := false
	for _, v := range b {
		if v != 0 {
			nonzero = true
			break
		}
	}
	return strings.ToLower(raw), nonzero
}
func projectLangfuse(records []TraceRecord, report *LangfuseAuditReport) ([]byte, error) {
	report.RecorderCount = len(records)
	if len(records) > langfuseMaxRecords {
		report.OmittedCount = len(records) - langfuseMaxRecords
		records = records[len(records)-langfuseMaxRecords:]
	}
	report.ObservedCount = len(records)
	reasons := map[string]int{}
	spans := make([]map[string]any, 0, len(records))
	seen := map[string]bool{}
	for _, r := range records {
		id, good := strictHexID(strings.TrimPrefix(r.TraceID, "n07-"), 32)
		if !good {
			reasons["trace_id_not_nonzero_16_byte_hex"]++
			continue
		}
		sid, good := strictHexID(r.SpanID, 16)
		if !good {
			reasons["span_id_not_nonzero_8_byte_hex"]++
			continue
		}
		if r.StartedAt.IsZero() || r.EndedAt.IsZero() || r.StartedAt.UnixNano() <= 0 || r.EndedAt.UnixNano() < r.StartedAt.UnixNano() || r.EndedAt.Before(r.StartedAt) || !time.Unix(0, r.StartedAt.UnixNano()).Equal(r.StartedAt) || !time.Unix(0, r.EndedAt.UnixNano()).Equal(r.EndedAt) {
			reasons["invalid_timestamp_order"]++
			continue
		}
		identity := id + sid
		if seen[identity] {
			reasons["duplicate_trace_span_identity"]++
			continue
		}
		seen[identity] = true
		// No raw operation names, error strings, payloads, user metadata or secrets.
		code := 1
		if r.Error != "" {
			code = 2
		}
		spans = append(spans, map[string]any{"traceId": id, "spanId": sid, "name": "N07.recorded.operation", "startTimeUnixNano": strconv.FormatInt(r.StartedAt.UnixNano(), 10), "endTimeUnixNano": strconv.FormatInt(r.EndedAt.UnixNano(), 10), "attributes": []any{}, "events": []any{}, "status": map[string]int{"code": code}})
	}
	report.StrictReasons = reasons
	report.ProjectedCount = len(spans)
	report.StrictRejected = len(records) - len(spans)
	outer := []any{map[string]any{"resource": map[string]any{"attributes": []any{}}, "scopeSpans": []any{map[string]any{"scope": map[string]any{"name": "SOUL.N07", "attributes": []any{}}, "spans": spans}}}}
	raw, err := json.Marshal(outer)
	if err != nil {
		return nil, err
	}
	if len(raw) > langfuseMaxWire {
		return nil, errors.New("projection too large")
	}
	hash := sha256.Sum256(raw)
	report.ProjectionSHA256 = hex.EncodeToString(hash[:])
	return raw, nil
}

type langfuseLimitedBuffer struct{ buffer bytes.Buffer }

func (b *langfuseLimitedBuffer) Write(p []byte) (int, error) {
	if len(p) > 65536-b.buffer.Len() {
		return 0, errors.New("Langfuse proof exceeds bound")
	}
	return b.buffer.Write(p)
}
func LangfuseConfigurationStatus(state string) LangfuseAuditReport {
	if state != "OPTION_DISABLED" {
		state = "UNCONFIRMED_CONFIGURATION"
	}
	return LangfuseAuditReport{Status: state, SourcePin: LangfuseSourcePin, SourceSHA256: LangfuseSourceSHA256, Scope: "LOCAL_OTLP_PROJECTION_SHAPE_NOT_EXPORT_DELIVERY_STORAGE_OR_LLM_OBSERVABILITY"}
}
func (a *LangfuseAudit) Audit(ctx context.Context, records []TraceRecord) LangfuseAuditReport {
	report := LangfuseConfigurationStatus("OPTION_DISABLED")
	if a == nil {
		return report
	}
	if len(records) == 0 {
		report.Status = "EMPTY_NO_OBSERVATION"
		return report
	}
	report.Status = "UNCONFIRMED"
	raw, err := projectLangfuse(records, &report)
	if err != nil || ctx == nil {
		return report
	}
	if report.ProjectedCount == 0 {
		report.Status = "STRICT_REJECTED"
		return report
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	case <-ctx.Done():
		return report
	}
	bridge, err := verifiedLangfuseBridge(a.bridge, a.digest)
	if err != nil {
		return report
	}
	source := filepath.Join(filepath.Dir(a.bridge), "../external/langfuse/packages/shared/src/server/otel/utils.ts")
	cmd := exec.CommandContext(ctx, a.node, "--no-warnings", "--input-type=module", "--eval", string(bridge), "--", "--soul-source", source)
	cmd.Env = []string{"LANG=C"}
	cmd.Stdin = bytes.NewReader(raw)
	cmd.Stderr = io.Discard
	var out langfuseLimitedBuffer
	cmd.Stdout = &out
	if err = cmd.Run(); err != nil {
		return report
	}
	var proof struct {
		SourcePin    string              `json:"source_pin"`
		SourceSHA256 string              `json:"source_sha256"`
		Result       LangfuseNativeProof `json:"result"`
	}
	dec := json.NewDecoder(bytes.NewReader(out.buffer.Bytes()))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&proof); err != nil {
		return report
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return report
	}
	if proof.SourcePin != LangfuseSourcePin || proof.SourceSHA256 != LangfuseSourceSHA256 || proof.Result.TotalSpanCount != report.ProjectedCount || proof.Result.InvalidSpanCount < 0 || proof.Result.InvalidSpanCount > proof.Result.TotalSpanCount || proof.Result.MalformedCollectionCount < 0 {
		return report
	}
	report.Native = &proof.Result
	if proof.Result.InvalidSpanCount > 0 || proof.Result.MalformedCollectionCount > 0 {
		report.Status = "NATIVE_SHAPE_REJECTED"
	} else if report.StrictRejected > 0 || report.OmittedCount > 0 {
		report.Status = "PARTIAL"
	} else {
		report.Status = "VALIDATED"
	}
	return report
}
