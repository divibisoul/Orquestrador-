package observability

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLiveLangfuseTraceAudit(t *testing.T) {
	node, bridge, digest := os.Getenv("SOUL_LANGFUSE_TEST_NODE"), os.Getenv("SOUL_LANGFUSE_TEST_BRIDGE"), os.Getenv("SOUL_LANGFUSE_TEST_SHA256")
	if node == "" || bridge == "" || digest == "" {
		t.Skip("native Langfuse source required")
	}
	audit, err := NewLangfuseAudit(node, bridge, digest)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	records := []TraceRecord{
		{TraceID: "n07-1234567890abcdef1234567890abcdef", SpanID: "1234567890abcdef", StartedAt: now, EndedAt: now.Add(time.Millisecond), Operation: "normal", Error: "SECRET-DO-NOT-EXPORT"},
		{TraceID: "bad-custom-private-trace", SpanID: "abcdef1234567890", StartedAt: now, EndedAt: now.Add(time.Millisecond)},
	}
	report := audit.Audit(context.Background(), records)
	if report.Status != "PARTIAL" || report.StrictRejected != 1 || report.Native == nil || report.Native.TotalSpanCount != 1 || report.Native.InvalidSpanCount != 0 {
		t.Fatalf("%+v", report)
	}
}

func TestLangfuseProjectionPreservesOriginalAndBounds(t *testing.T) {
	now := time.Now()
	records := make([]TraceRecord, langfuseMaxRecords+2)
	for i := range records {
		records[i] = TraceRecord{TraceID: "n07-1234567890abcdef1234567890abcdef", SpanID: fmt.Sprintf("%016x", i+1), Operation: "PRIVATE-OPERATION", Error: "PRIVATE-ERROR", StartedAt: now, EndedAt: now.Add(time.Second)}
	}
	records[len(records)-1].SpanID = "0000000000000000"
	report := LangfuseAuditReport{}
	raw, err := projectLangfuse(records, &report)
	if err != nil {
		t.Fatal(err)
	}
	if report.OmittedCount != 2 || report.ObservedCount != 256 || report.ProjectedCount != 255 || report.StrictRejected != 1 {
		t.Fatalf("%+v", report)
	}
	if strings.Contains(string(raw), "PRIVATE") || strings.Contains(string(raw), "n07-123456") {
		t.Fatal("private or unnormalized content leaked")
	}
	if records[2].TraceID != "n07-1234567890abcdef1234567890abcdef" {
		t.Fatal("canonical trace overwritten")
	}
}

func TestLangfuseProjectionRejectsNormalizedDuplicatesAndInvalidTimes(t *testing.T) {
	now := time.Now()
	valid := TraceRecord{TraceID: "n07-1234567890abcdef1234567890abcdef", SpanID: "abcdef1234567890", StartedAt: now, EndedAt: now.Add(time.Second), Operation: "PRIVATE", Error: "SECRET"}
	alias := valid
	alias.TraceID = "1234567890ABCDEF1234567890ABCDEF"
	alias.SpanID = "ABCDEF1234567890"
	zeroTrace := valid
	zeroTrace.TraceID = strings.Repeat("0", 32)
	zeroSpan := valid
	zeroSpan.SpanID = strings.Repeat("0", 16)
	backwards := valid
	backwards.EndedAt = now.Add(-time.Second)
	overflow := valid
	overflow.StartedAt = time.Date(2555, 1, 1, 0, 0, 0, 0, time.UTC)
	overflow.EndedAt = overflow.StartedAt.Add(time.Second)
	report := LangfuseAuditReport{}
	raw, err := projectLangfuse([]TraceRecord{valid, alias, zeroTrace, zeroSpan, backwards, overflow}, &report)
	if err != nil || report.StrictRejected != 5 || report.ProjectedCount != 1 || report.StrictReasons["duplicate_trace_span_identity"] != 1 || report.StrictReasons["invalid_timestamp_order"] != 2 {
		t.Fatalf("bad projection: %+v, %v", report, err)
	}
	if strings.Contains(string(raw), "PRIVATE") || strings.Contains(string(raw), "SECRET") {
		t.Fatal("content leaked")
	}
}
func TestLangfuseNativeRecorderReadOnlyAndConfiguration(t *testing.T) {
	node, bridge, digest := os.Getenv("SOUL_LANGFUSE_TEST_NODE"), os.Getenv("SOUL_LANGFUSE_TEST_BRIDGE"), os.Getenv("SOUL_LANGFUSE_TEST_SHA256")
	if node == "" || bridge == "" || digest == "" {
		t.Skip("native source required")
	}
	audit, err := NewLangfuseAudit(node, bridge, digest)
	if err != nil {
		t.Fatal(err)
	}
	ResetTraces()
	defer ResetTraces()
	_, valid := Start(context.Background(), "private-operation", "", 0)
	End(valid, errors.New("private-error"))
	_, legacy := Start(context.Background(), "legacy-operation", "legacy-private", 0)
	End(legacy, nil)
	before := SnapshotTraces()
	first := audit.Audit(context.Background(), before)
	second := audit.Audit(context.Background(), SnapshotTraces())
	if !reflect.DeepEqual(before, SnapshotTraces()) || !reflect.DeepEqual(first, second) {
		t.Fatal("read changed recorder or result")
	}
	if first.Status != "PARTIAL" || first.ProjectedCount != 1 || first.StrictRejected != 1 || first.Native == nil || first.Native.TotalSpanCount != 1 {
		t.Fatalf("bad actual recorder witness: %+v", first)
	}
	var disabled *LangfuseAudit
	if r := disabled.Audit(context.Background(), before); r.Status != "OPTION_DISABLED" || r.RecorderCount != 0 {
		t.Fatalf("disabled audit read recorder: %+v", r)
	}
	wrong := filepath.Join(t.TempDir(), "wrong.mjs")
	raw := []byte("throw new Error('not reviewed')")
	if err := os.WriteFile(wrong, raw, 0600); err != nil {
		t.Fatal(err)
	}
	h := sha256.Sum256(raw)
	if _, err := NewLangfuseAudit(node, wrong, hex.EncodeToString(h[:])); err == nil {
		t.Fatal("arbitrary bridge accepted")
	}
	if r := LangfuseConfigurationStatus("VALIDATED"); r.Status != "UNCONFIRMED_CONFIGURATION" || r.Native != nil {
		t.Fatalf("configuration certified falsely: %+v", r)
	}
	var limited langfuseLimitedBuffer
	if _, err := io.Copy(&limited, strings.NewReader(strings.Repeat("x", 65537))); err == nil || limited.buffer.Len() > 65536 {
		t.Fatal("output bound bypass")
	}
}
