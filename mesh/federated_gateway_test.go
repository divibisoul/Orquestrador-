package mesh

import (
	"context"
	"github.com/divibisoul/Orquestrador-/protocol"
	"strings"
	"testing"
	"time"
)

func TestCapabilityInDescriptionRequiresExecutableCapabilities(t *testing.T) {
	declarativeOnly := map[string]any{"operations": []any{"audio.transcribe@1.0.0", "tool.run@1.2.0"}}
	if capabilityInDescription(declarativeOnly, "audio.transcribe") {
		t.Fatal("declarative operations must not prove executability")
	}

	executable := map[string]any{"executableCapabilities": []any{"audio.transcribe@1.0.0", "tool.run@1.2.0"}}
	if !capabilityInDescription(executable, "audio.transcribe") {
		t.Fatal("expected executable capability to be discoverable")
	}
	if !capabilityInDescription(executable, "audio.transcribe@1.0.0") {
		t.Fatal("expected exact executable version to be discoverable")
	}
	if capabilityInDescription(executable, "audio.transcribe@2.0.0") {
		t.Fatal("unexpected incompatible executable version")
	}
	if capabilityInDescription(executable, "audio.synthesize") {
		t.Fatal("unexpected undiscovered capability")
	}
}

func TestIOReadLimitedRejectsOversizePayload(t *testing.T) {
	if _, err := ioReadLimited(strings.NewReader("12345"), 4); err == nil {
		t.Fatal("expected oversized payload to be rejected")
	}
}

func TestFederatedParallelConstants(t *testing.T) {
	if maxFederatedParallelTasks < 1 {
		t.Fatal("parallel limit must be positive")
	}
	if federatedTaskTimeout <= 0 {
		t.Fatal("task timeout must be positive")
	}
	if federatedTaskTimeout > time.Hour {
		t.Fatal("task timeout unreasonably large")
	}
}

func TestFederatedRouteRecognizesExactLocalVersion(t *testing.T) {
	e := newTestGateway(t).Engine
	if err := e.Register("sara.test@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) { return protocol.Result{}, nil }); err != nil {
		t.Fatal(err)
	}
	if !isLocalOperation(e, "sara.test@1.0.0") {
		t.Fatal("exact registered capability incorrectly delegated")
	}
	if isLocalOperation(e, "sara.test@2.0.0") {
		t.Fatal("incompatible version routed")
	}
}
