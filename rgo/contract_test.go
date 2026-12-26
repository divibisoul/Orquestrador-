package rgo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func validEnvelope() Envelope {
	var e Envelope
	e.SchemaVersion = SchemaVersion
	e.FindingID = "finding-1"
	e.ObjectID = "object-1"
	e.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	e.CorrelationID = "corr-1"
	e.TraceID = "trace-1"
	e.Source.System = "BugShield"
	e.Source.Module = "Scanner"
	e.Source.Version = "1.2.0"
	e.Epistemic.Mode = Inspection
	e.Epistemic.Verification = Verified
	e.Actionability.Status = Actionable
	e.Failure.Type = "BUG"
	e.Failure.Description = "known failing behavior"
	e.Failure.Nature = "execution"
	e.CorrectionBoundary.ProblemToResolve = "prevent failing behavior"
	e.CorrectionBoundary.RequiredProperty = "deterministic validation before execution"
	e.Evidence = []EvidenceRef{{ID: "ev-1", Kind: "test", Ref: "test://case-1"}}
	e.Provenance.Origin = "test"
	e.Provenance.InputHash = "sha256:test"
	return DeriveDual(e)
}

func TestEnvelopeValidationAndDual(t *testing.T) {
	e := validEnvelope()
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
	if e.Dual.Status != DualDerived || e.Dual.Property == "" {
		t.Fatalf("dual not derived: %#v", e.Dual)
	}
	if len(e.Dual.EvidenceRefs) != 1 || e.Dual.EvidenceRefs[0] != "ev-1" {
		t.Fatalf("dual evidence not bound: %#v", e.Dual.EvidenceRefs)
	}
	h, err := CanonicalHash(e)
	if err != nil || !strings.HasPrefix(h, "sha256:") {
		t.Fatalf("hash failure: %v %q", err, h)
	}
}

func TestMissingRequiredPropertyDoesNotInventDual(t *testing.T) {
	e := validEnvelope()
	e.CorrectionBoundary.RequiredProperty = ""
	e = DeriveDual(e)
	if e.Dual.Status != DualUnresolved {
		t.Fatalf("expected unresolved dual, got %s", e.Dual.Status)
	}
}

func TestEnvelopeRejectsInvalidEnumAndInconsistentDual(t *testing.T) {
	t.Run("invalid epistemic mode", func(t *testing.T) {
		e := validEnvelope()
		e.Epistemic.Mode = EpistemicMode("MAGIC")
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "RGO_EPISTEMIC_MODE_INVALID") {
			t.Fatalf("expected invalid epistemic mode, got %v", err)
		}
	})
	t.Run("invalid actionability", func(t *testing.T) {
		e := validEnvelope()
		e.Actionability.Status = ActionabilityStatus("MAYBE")
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "RGO_ACTIONABILITY_INVALID") {
			t.Fatalf("expected invalid actionability, got %v", err)
		}
	})
	t.Run("dual property must match correction boundary", func(t *testing.T) {
		e := validEnvelope()
		e.Dual.Property = "different-property"
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "RGO_DUAL_PROPERTY_MISMATCH") {
			t.Fatalf("expected dual property mismatch, got %v", err)
		}
	})
	t.Run("dual evidence must bind every evidence ref in order", func(t *testing.T) {
		e := validEnvelope()
		e.Dual.EvidenceRefs = []string{"other-evidence"}
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "RGO_DUAL_EVIDENCE_MISMATCH") {
			t.Fatalf("expected dual evidence mismatch, got %v", err)
		}
	})
	t.Run("invalid capability state", func(t *testing.T) {
		e := validEnvelope()
		e.Capability.State = CapabilityState("DONE")
		if err := e.Validate(); err == nil || !strings.Contains(err.Error(), "RGO_CAPABILITY_STATE_INVALID") {
			t.Fatalf("expected invalid capability state, got %v", err)
		}
	})
}

func TestEnvelopeAllowsUnresolvedDualWithoutInventingProperty(t *testing.T) {
	e := validEnvelope()
	e.CorrectionBoundary.RequiredProperty = ""
	e = DeriveDual(e)
	if err := e.Validate(); err != nil {
		t.Fatalf("unresolved dual should remain valid: %v", err)
	}
	if e.Dual.Status != DualUnresolved || e.Dual.Property != "" || len(e.Dual.EvidenceRefs) != 0 {
		t.Fatalf("unexpected unresolved dual: %#v", e.Dual)
	}
}

func TestCanonicalCrossRuntimeFixture(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("schema", "fixtures", "valid-envelope-1.0.0.json"))
	if err != nil {
		t.Fatal(err)
	}
	var envelope Envelope
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	if err := envelope.Validate(); err != nil {
		t.Fatalf("canonical fixture rejected: %v", err)
	}
	if envelope.SchemaVersion != SchemaVersion || envelope.Dual.Property != envelope.CorrectionBoundary.RequiredProperty {
		t.Fatalf("fixture does not match canonical contract: %#v", envelope)
	}
}

func TestCanonicalJSONSchemaIsParseableAndVersioned(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("schema", "rgo-finding-1.0.0.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatalf("invalid JSON Schema document: %v", err)
	}
	if schema["$schema"] != "https://json-schema.org/draft/2020-12/schema" {
		t.Fatalf("unexpected JSON Schema dialect: %v", schema["$schema"])
	}
	properties, ok := schema["properties"].(map[string]any)
	if !ok {
		t.Fatal("schema properties missing")
	}
	version, ok := properties["schema_version"].(map[string]any)
	if !ok || version["const"] != SchemaVersion {
		t.Fatalf("schema version constant mismatch: %#v", version)
	}
}
