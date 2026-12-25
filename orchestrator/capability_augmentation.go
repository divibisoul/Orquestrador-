package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const (
	CapabilityAugmentationResolveOperation  = "soul.capability.augment.resolve@1.0.0"
	CapabilityAugmentationDescribeOperation = "soul.capability.augment.describe@1.0.0"
)

type capabilityAugmentationProvider struct {
	Role         string   `json:"role"`
	Capabilities []string `json:"capabilities"`
	State        string   `json:"state"`
}

type capabilityAugmentationComponent struct {
	Repository         string   `json:"repository"`
	NativeCapabilities []string `json:"native_capabilities"`
	Augmenters         []string `json:"augmenters"`
}

type capabilityAugmentationService struct {
	Repository         string   `json:"repository"`
	Capabilities       []string `json:"capabilities"`
	Augmenters         []string `json:"augmenters"`
	AdapterOwner       string   `json:"adapter_owner,omitempty"`
	AdapterAgent       string   `json:"adapter_agent,omitempty"`
	InvocationBoundary string   `json:"invocation_boundary,omitempty"`
	MeshIdentity       bool     `json:"mesh_identity"`
	MeshPeer           bool     `json:"mesh_peer,omitempty"`
	MeshAccess         []string `json:"mesh_access,omitempty"`
}

type capabilityAugmentationManifest struct {
	NativeComponents   map[string]capabilityAugmentationComponent `json:"native_components"`
	TransversalServices map[string]capabilityAugmentationService   `json:"transversal_services"`
	ExternalServices    map[string]capabilityAugmentationService   `json:"external_services"`
	Providers           map[string]capabilityAugmentationProvider  `json:"providers"`
	RuntimePolicy       map[string]any                             `json:"runtime_policy"`
}

type CapabilityAugmentationPlan struct {
	Component          string   `json:"component"`
	OwnerKind          string   `json:"owner_kind"`
	NativeCapability   string   `json:"native_capability,omitempty"`
	NativeOwner        string   `json:"native_owner"`
	Augmenters         []string `json:"augmenters"`
	AvailableProviders []string `json:"available_providers"`
	BlockedProviders   []string `json:"blocked_providers"`
	ExecutionPolicy    string   `json:"execution_policy"`
	EvidenceState      string   `json:"evidence_state"`
}

func loadCapabilityAugmentationManifest() (capabilityAugmentationManifest, error) {
	candidates := []string{}
	if p := strings.TrimSpace(os.Getenv("SOUL_NATIVE_AUGMENTATION_PATH")); p != "" {
		candidates = append(candidates, p)
	}
	if cwd, err := os.Getwd(); err == nil {
		for dir := filepath.Clean(cwd); ; dir = filepath.Dir(dir) {
			candidates = append(candidates, filepath.Join(dir, "integrations", "native-capability-augmentation.json"))
			parent := filepath.Dir(dir)
			if parent == dir {
				break
			}
		}
	}
	var last error
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err != nil {
			last = err
			continue
		}
		var m capabilityAugmentationManifest
		if err := json.Unmarshal(data, &m); err != nil {
			last = err
			continue
		}
		if len(m.NativeComponents) != 7 || len(m.TransversalServices) != 1 || len(m.ExternalServices) != 1 || len(m.Providers) != 16 {
			last = errors.New("native augmentation manifest must contain 7 nuclei, 1 transversal service, 1 external service and 16 providers")
			continue
		}
		missingNucleus := ""
		for _, id := range []string{"N01", "N02", "N03", "N04", "N05", "N06", "N07"} {
			if _, ok := m.NativeComponents[id]; !ok {
				missingNucleus = id
				break
			}
		}
		if missingNucleus != "" {
			last = errors.New("native augmentation manifest is missing nucleus: " + missingNucleus)
			continue
		}
		if _, ok := m.NativeComponents["SARA"]; ok {
			last = errors.New("SARA must remain a transversal service, not a native nucleus")
			continue
		}
		if _, ok := m.NativeComponents["JEV"]; ok {
			last = errors.New("JEV must remain an external service, not a native nucleus")
			continue
		}
				sara, saraOK := m.TransversalServices["SARA"]
		if !saraOK || sara.MeshIdentity || sara.MeshPeer || len(sara.MeshAccess) != 0 {
			last = errors.New("SARA must remain a transversal service without Mesh identity, peer or direct Mesh access")
			continue
		}
		jev, ok := m.ExternalServices["JEV"]
		if !ok || jev.AdapterOwner != "N07" || jev.AdapterAgent != "n07.jev" || jev.MeshIdentity || jev.MeshPeer || len(jev.MeshAccess) != 0 {
			last = errors.New("JEV external-service boundary must be owned by the N07 adapter and have no Mesh identity, peer or direct Mesh access")
			continue
		}
		return m, nil
	}
	if last == nil {
		last = errors.New("native augmentation manifest not found")
	}
	return capabilityAugmentationManifest{}, last
}

func ResolveCapabilityAugmentation(ctx context.Context, component, capability string) (CapabilityAugmentationPlan, error) {
	if ctx == nil {
		return CapabilityAugmentationPlan{}, errors.New("context is nil")
	}
	if err := ctx.Err(); err != nil {
		return CapabilityAugmentationPlan{}, err
	}
	component = strings.ToUpper(strings.TrimSpace(component))
	capability = strings.TrimSpace(capability)

	manifest, err := loadCapabilityAugmentationManifest()
	if err != nil {
		return CapabilityAugmentationPlan{}, err
	}

	c, ok := manifest.NativeComponents[component]
	ownerKind := "NATIVE_NUCLEUS"
	if !ok {
		if service, exists := manifest.TransversalServices[component]; exists {
			c = capabilityAugmentationComponent{
				Repository:         service.Repository,
				NativeCapabilities: service.Capabilities,
				Augmenters:         service.Augmenters,
			}
			ownerKind = "TRANSVERSAL_SERVICE"
		} else if _, external := manifest.ExternalServices[component]; external {
			return CapabilityAugmentationPlan{
				Component:       component,
				OwnerKind:       "EXTERNAL_SERVICE",
				NativeOwner:     "N07",
				ExecutionPolicy: "external service is invoked only through its N07-owned adapter",
				EvidenceState:   "BLOCKED",
			}, errors.New("external service cannot be resolved as a native SOUL capability owner: " + component)
		} else {
			return CapabilityAugmentationPlan{}, errors.New("unknown SOUL capability owner: " + component)
		}
	}

	plan := CapabilityAugmentationPlan{
		Component:          component,
		OwnerKind:          ownerKind,
		NativeOwner:        component,
		Augmenters:         []string{},
		AvailableProviders: []string{},
		BlockedProviders:   []string{},
		ExecutionPolicy:    "native owner executes first; external provider requires explicit adapter/configuration/evidence",
		EvidenceState:      "PROJECTED",
	}

	for _, providerID := range c.Augmenters {
		p, exists := manifest.Providers[providerID]
		if !exists {
			plan.BlockedProviders = append(plan.BlockedProviders, providerID)
			continue
		}
		plan.Augmenters = append(plan.Augmenters, providerID)
		if strings.EqualFold(p.State, "ADAPTER_BOUND") {
			plan.AvailableProviders = append(plan.AvailableProviders, providerID)
		} else {
			plan.BlockedProviders = append(plan.BlockedProviders, providerID)
		}
	}

	if capability != "" {
		foundNative := false
		for _, c := range c.NativeCapabilities {
			if c == capability {
				foundNative = true
				break
			}
		}
		if !foundNative {
			plan.EvidenceState = "BLOCKED"
			return plan, errors.New("native capability is not registered: " + capability)
		}
		plan.NativeCapability = capability
	}

	return plan, nil
}

func RegisterCapabilityAugmentationOperations(e *Engine) error {
	if e == nil {
		return errors.New("engine is nil")
	}
	if err := e.Register(CapabilityAugmentationDescribeOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil {
			return protocol.Result{}, err
		}
		manifest, err := loadCapabilityAugmentationManifest()
		if err != nil {
			return protocol.Result{}, err
		}
		raw, err := json.Marshal(map[string]any{
			"components":          len(manifest.NativeComponents),
			"nuclei":              len(manifest.NativeComponents),
			"transversal_services": len(manifest.TransversalServices),
			"external_services":   len(manifest.ExternalServices),
			"providers":           len(manifest.Providers),
			"operation":  CapabilityAugmentationResolveOperation,
			"policy":     manifest.RuntimePolicy,
		})
		if err != nil {
			return protocol.Result{}, err
		}
		return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.capability-augmentation", Target: m.Source, Status: "ok", Metadata: map[string]string{"description_json": string(raw)}}, nil
	}); err != nil {
		return err
	}

	return e.Register(CapabilityAugmentationResolveOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		plan, err := ResolveCapabilityAugmentation(ctx, m.Metadata["component"], m.Metadata["capability"])
		if err != nil {
			return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.capability-augmentation", Target: m.Source, Status: "error", Error: err.Error(), Metadata: map[string]string{"evidence_state": plan.EvidenceState}}, err
		}
		raw, err := json.Marshal(plan)
		if err != nil {
			return protocol.Result{}, err
		}
		return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.capability-augmentation", Target: m.Source, Status: "ok", Metadata: map[string]string{"plan_json": string(raw)}}, nil
	})
}
