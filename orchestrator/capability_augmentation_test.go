package orchestrator

import (
	"context"
	"testing"
)

func TestCapabilityAugmentationManifestCovers25RepositoryFabric(t *testing.T) {
	m, err := loadCapabilityAugmentationManifest()
	if err != nil {
		t.Fatal(err)
	}
	if len(m.NativeComponents) != 7 {
		t.Fatalf("nuclei=%d want=7", len(m.NativeComponents))
	}
	if len(m.TransversalServices) != 1 || m.TransversalServices["SARA"].Repository != "divibisoul/SARA" {
		t.Fatalf("transversal services=%v want=SARA", m.TransversalServices)
	}
	if len(m.ExternalServices) != 1 || m.ExternalServices["JEV"].AdapterOwner != "N07" {
		t.Fatalf("external services=%v want=JEV via N07", m.ExternalServices)
	}
	if len(m.Providers) != 16 {
		t.Fatalf("providers=%d want=16", len(m.Providers))
	}
}

func TestCapabilityAugmentationSelectsFunctionalProvider(t *testing.T) {
	plan, err := ResolveCapabilityAugmentation(context.Background(), "N03", "audio.transcribe")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, id := range plan.Augmenters {
		if id == "whisper" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("whisper missing from N03 audio.transcribe augmentation")
	}
	if plan.EvidenceState != "PROJECTED" {
		t.Fatalf("evidence=%s want=PROJECTED", plan.EvidenceState)
	}
}

func TestCapabilityAugmentationRejectsUnknownNativeCapability(t *testing.T) {
	plan, err := ResolveCapabilityAugmentation(context.Background(), "N03", "not.real")
	if err == nil {
		t.Fatal("expected rejection")
	}
	if plan.EvidenceState != "BLOCKED" {
		t.Fatalf("evidence=%s want=BLOCKED", plan.EvidenceState)
	}
}

func TestCapabilityAugmentationKeepsSARATransversal(t *testing.T) {
	plan, err := ResolveCapabilityAugmentation(context.Background(), "SARA", "sara.audit")
	if err != nil {
		t.Fatal(err)
	}
	if plan.OwnerKind != "TRANSVERSAL_SERVICE" || plan.NativeOwner != "SARA" {
		t.Fatalf("owner_kind=%s owner=%s want transversal SARA", plan.OwnerKind, plan.NativeOwner)
	}
}

func TestCapabilityAugmentationRejectsJEVAsNativeOwner(t *testing.T) {
	plan, err := ResolveCapabilityAugmentation(context.Background(), "JEV", "jev.systemone@1.0.0")
	if err == nil {
		t.Fatal("JEV must remain an external service, not a native capability owner")
	}
	if plan.OwnerKind != "EXTERNAL_SERVICE" || plan.EvidenceState != "BLOCKED" {
		t.Fatalf("owner_kind=%s evidence=%s want external/BLOCKED", plan.OwnerKind, plan.EvidenceState)
	}
}
