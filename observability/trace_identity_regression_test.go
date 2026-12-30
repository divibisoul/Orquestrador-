package observability

import (
	"context"
	"strings"
	"testing"
)

// The strict wire validator must not certify an all-zero trace identifier.
// Recorder compatibility is separate: preserve a legacy trace and reject it
// only from the strict projection, not from the original operation.
func TestValidateTraceIDRejectsZeroWithoutRewritingLegacyRecorder(t *testing.T) {
	if err := ValidateTraceID(strings.Repeat("0", 32)); err == nil {
		t.Fatal("all-zero OTLP trace identity certified")
	}
	if err := ValidateTraceID("1234567890abcdef1234567890abcdef"); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTraceID("invalid-legacy"); err == nil {
		t.Fatal("legacy identity incorrectly certified")
	}
	ResetTraces()
	defer ResetTraces()
	_, span := Start(context.Background(), "legacy.operation", "invalid-legacy", 0)
	End(span, nil)
	got := SnapshotTraces()
	if len(got) != 1 || got[0].TraceID != "invalid-legacy" {
		t.Fatalf("legacy original lost: %+v", got)
	}
}
