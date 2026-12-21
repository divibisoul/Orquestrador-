package observability

import (
	"context"
	"errors"
	"testing"
)

func TestStartPreservesCorrelationAndEndRecordsOnce(t *testing.T) {
	ResetTraces()
	t.Cleanup(ResetTraces)

	const correlationID = "0123456789abcdef0123456789abcdef"
	ctx, span := Start(context.Background(), "specialist.test", correlationID, 1)
	if got := TraceID(ctx); got != correlationID {
		t.Fatalf("TraceID() = %q, want %q", got, correlationID)
	}
	if span == nil {
		t.Fatal("Start returned a nil span")
	}

	End(span, errors.New("expected test error"))
	End(span, errors.New("second end must be ignored"))

	records := SnapshotTraces()
	if len(records) != 1 {
		t.Fatalf("got %d records, want exactly one", len(records))
	}
	record := records[0]
	if record.TraceID != correlationID {
		t.Fatalf("record trace ID = %q, want %q", record.TraceID, correlationID)
	}
	if record.Operation != "specialist.test" {
		t.Fatalf("record operation = %q", record.Operation)
	}
	if record.SpanID == "" || record.StartedAt.IsZero() || record.EndedAt.IsZero() {
		t.Fatalf("record is missing span identity or timestamps: %#v", record)
	}
	if record.Duration < 0 {
		t.Fatalf("record duration must not be negative: %s", record.Duration)
	}
	if record.Error != "expected test error" {
		t.Fatalf("record error = %q", record.Error)
	}
}

func TestStartCreatesValidTraceAndSpanIDsWhenCorrelationIsMissing(t *testing.T) {
	ResetTraces()
	t.Cleanup(ResetTraces)

	ctx, span := Start(context.Background(), "generated-id.test", "", 1)
	if span == nil {
		t.Fatal("Start returned a nil span")
	}
	if err := ValidateTraceID(TraceID(ctx)); err != nil {
		t.Fatalf("generated trace ID is invalid: %v", err)
	}
	if err := ValidateTraceID(span.traceID); err != nil {
		t.Fatalf("span trace ID is invalid: %v", err)
	}
	if len(span.spanID) != 16 {
		t.Fatalf("span ID length = %d, want 16 hexadecimal characters", len(span.spanID))
	}
	if _, err := newID(8); err != nil {
		t.Fatalf("secure ID generation failed: %v", err)
	}
}

func TestSnapshotIsDefensiveAndRecorderRetentionIsBounded(t *testing.T) {
	ResetTraces()
	originalCapacity := globalRecorder.capacity
	globalRecorder.capacity = 2
	t.Cleanup(func() {
		globalRecorder.capacity = originalCapacity
		ResetTraces()
	})

	for i := 0; i < 3; i++ {
		_, span := Start(context.Background(), "retention.test", "0123456789abcdef0123456789abcdef", 1)
		End(span, nil)
	}

	snapshot := SnapshotTraces()
	if len(snapshot) != 2 {
		t.Fatalf("retained %d records, want capacity 2", len(snapshot))
	}
	snapshot[0].Operation = "mutated outside recorder"
	if got := SnapshotTraces()[0].Operation; got == "mutated outside recorder" {
		t.Fatal("SnapshotTraces exposed mutable recorder storage")
	}
}
