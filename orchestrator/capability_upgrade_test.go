package orchestrator

import (
	"context"
	"testing"
)

func TestResolveCapabilityUpgradeExposesAllProviders(t *testing.T) {
	plan, err := ResolveCapabilityUpgrade(context.Background(), "N07", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.FederatedSources) != 16 {
		t.Fatalf("providers=%d want=16", len(plan.FederatedSources))
	}
	if !plan.RequiresExplicitAdapter || !plan.NoFakeRuntimeSuccess {
		t.Fatal("activation policy weakened")
	}
}

func TestResolveCapabilityUpgradeUsesDirectFunctionalAffinity(t *testing.T) {
	plan, err := ResolveCapabilityUpgrade(context.Background(), "N03", "speech-to-text")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range plan.DirectAugmenters {
		if p.ID == "whisper" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("whisper direct affinity missing for N03 speech-to-text")
	}
}

func TestResolveCapabilityUpgradeRejectsJEVAsNativeComponent(t *testing.T) {
	if _, err := ResolveCapabilityUpgrade(context.Background(), "JEV", ""); err == nil {
		t.Fatal("JEV is an external service and must not be accepted as a native SOUL component")
	} else if err.Error() != "unknown SOUL component: JEV" {
		t.Fatalf("unexpected error for external JEV component: %v", err)
	}
}

func TestSOULComponentAuthoritiesPreserveCanonicalOwnership(t *testing.T) {
	want := []string{"N01", "N02", "N03", "N04", "N05", "N06", "N07", "SARA"}
	if len(soulComponentAuthorities) != len(want) {
		t.Fatalf("component authorities=%d want=%d", len(soulComponentAuthorities), len(want))
	}
	for _, component := range want {
		if got, ok := soulComponentAuthorities[component]; !ok || got != component {
			t.Errorf("authority %q missing or mismatched: got=%q present=%v", component, got, ok)
		}
	}
	if _, ok := soulComponentAuthorities["JEV"]; ok {
		t.Fatal("JEV must remain an external service, not a component authority")
	}
}
