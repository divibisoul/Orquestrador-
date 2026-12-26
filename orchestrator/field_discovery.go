package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const FieldDiscoveryOperation = "soul.field.discover@1.0.0"

// FieldDiscoverySources connects N07's existing authorities without taking
// ownership of their state. Each callback remains the owner-specific boundary.
type FieldDiscoverySources struct {
	PeerNuclei       []string
	PeerConfigured   func(string) bool
	DiscoverPeer     func(context.Context, string) (map[string]any, error)
	SARAConfigured   bool
	SARACapabilities func(context.Context, string) (map[string]any, error)
	SARAState        func(context.Context, string) (map[string]any, error)
	ExternalDescribe func(context.Context, string) (map[string]any, error)
}

type fieldPeerObservation struct {
	Nucleus      string         `json:"nucleus"`
	Source       string         `json:"source"`
	Relation     string         `json:"relation"`
	State        string         `json:"state"`
	ObservedAt   time.Time      `json:"observed_at"`
	Correlation  string         `json:"correlation_id"`
	Capabilities []any          `json:"executable_capabilities,omitempty"`
	Discovery    map[string]any `json:"discovery,omitempty"`
	Error        string         `json:"error,omitempty"`
}

func RegisterFieldDiscoveryOperation(e *Engine, sources FieldDiscoverySources) error {
	if e == nil {
		return errors.New("orchestrator engine is required")
	}
	if len(sources.PeerNuclei) > 0 && sources.DiscoverPeer == nil {
		return errors.New("peer discovery callback is required when peer nuclei are declared")
	}
	seen := make(map[string]struct{}, len(sources.PeerNuclei))
	peers := make([]string, 0, len(sources.PeerNuclei))
	for _, nucleus := range sources.PeerNuclei {
		nucleus = strings.ToUpper(strings.TrimSpace(nucleus))
		if nucleus == "" {
			return errors.New("peer nucleus cannot be empty")
		}
		if _, exists := seen[nucleus]; exists {
			return fmt.Errorf("duplicate peer nucleus: %s", nucleus)
		}
		seen[nucleus] = struct{}{}
		peers = append(peers, nucleus)
	}

	return e.Register(FieldDiscoveryOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if ctx == nil {
			return protocol.Result{}, errors.New("context is nil")
		}
		correlation := strings.TrimSpace(message.CorrelationID)
		if correlation == "" {
			return protocol.Result{}, errors.New("correlation id is required")
		}
		now := time.Now().UTC()
		observations := make([]fieldPeerObservation, len(peers))
		var wg sync.WaitGroup
		for index, nucleus := range peers {
			index, nucleus := index, nucleus
			wg.Add(1)
			go func() {
				defer wg.Done()
				observation := fieldPeerObservation{
					Nucleus: nucleus, Source: protocol.N07, Relation: "canonical-mesh-discovery",
					State: "BLOCKED", ObservedAt: time.Now().UTC(), Correlation: correlation,
				}
				if sources.PeerConfigured != nil && !sources.PeerConfigured(nucleus) {
					observation.Error = "peer endpoint is not configured"
					observations[index] = observation
					return
				}
				probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
				defer cancel()
				discovery, err := sources.DiscoverPeer(probeCtx, nucleus)
				if err != nil {
					observation.State = "UNMEASURABLE"
					observation.Error = err.Error()
					observations[index] = observation
					return
				}
				observation.State = "REAL"
				observation.Discovery = discovery
				if raw, ok := discovery["executableCapabilities"].([]any); ok {
					observation.Capabilities = append([]any(nil), raw...)
				} else if raw, ok := discovery["executableCapabilities"].([]string); ok {
					for _, capability := range raw {
						observation.Capabilities = append(observation.Capabilities, capability)
					}
				}
				observations[index] = observation
			}()
		}
		wg.Wait()

		relations := make([]map[string]any, 0, len(peers)+2)
		peerBlocked := false
		for _, observation := range observations {
			if observation.State != "REAL" {
				peerBlocked = true
			}
			relations = append(relations, map[string]any{
				"source": observation.Source, "target": observation.Nucleus,
				"kind": observation.Relation, "state": observation.State,
				"correlation_id": observation.Correlation, "observed_at": observation.ObservedAt,
				"error": observation.Error,
			})
		}

		sara := map[string]any{"identity": "SARA", "relation": "sara-http-service", "state": "BLOCKED"}
		if !sources.SARAConfigured || sources.SARACapabilities == nil {
			sara["error"] = "SARA service is not configured or its capability boundary is unavailable"
		} else {
			probeCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
			capabilities, err := sources.SARACapabilities(probeCtx, correlation)
			cancel()
			if err != nil {
				sara["state"] = "UNMEASURABLE"
				sara["error"] = err.Error()
			} else {
				sara["state"] = "REAL"
				sara["capabilities"] = capabilities
				if ready, ok := capabilities["ready"].(bool); ok && !ready {
					sara["state"] = "BLOCKED"
					sara["error"] = "SARA reports ready=false"
				}
				if includeFieldState(message.Metadata) && sources.SARAState != nil {
					stateCtx, stateCancel := context.WithTimeout(ctx, 3*time.Second)
					state, stateErr := sources.SARAState(stateCtx, correlation)
					stateCancel()
					if stateErr != nil {
						sara["state_readback"] = "UNMEASURABLE"
						sara["state_error"] = stateErr.Error()
					} else {
						sara["state_readback"] = "REAL"
						sara["state_snapshot"] = state
					}
				} else {
					sara["state_readback"] = "NOT_REQUESTED"
				}
			}
		}
		saraState, _ := sara["state"].(string)
		relations = append(relations, map[string]any{
			"source": protocol.N07, "target": "SARA", "kind": "authenticated-sara-service",
			"state": saraState, "correlation_id": correlation, "observed_at": now,
		})

		external := map[string]any{"identity": "external-provider-field", "relation": "N07-external-adapter-registry", "state": "BLOCKED"}
		if sources.ExternalDescribe == nil {
			external["error"] = "external adapter registry is not registered"
		} else {
			externalCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
			description, err := sources.ExternalDescribe(externalCtx, correlation)
			cancel()
			if err != nil {
				external["state"] = "UNMEASURABLE"
				external["error"] = err.Error()
			} else {
				external["state"] = "REAL"
				external["inventory"] = description
			}
		}
		externalState, _ := external["state"].(string)
		relations = append(relations, map[string]any{
			"source": protocol.N07, "target": "external-providers",
			"kind": "bounded-external-adapter-registry", "state": externalState,
			"correlation_id": correlation, "observed_at": now,
		})

		overall := "COMPLETE"
		if peerBlocked || saraState != "REAL" || externalState != "REAL" {
			overall = "PARTIAL"
		}
		report := map[string]any{
			"schema_version":          "1.0.0",
			"operation":               FieldDiscoveryOperation,
			"overall_state":           overall,
			"overall_state_semantics": "COMPLETE means all configured discovery source classes returned an observable inventory; it does not mean every capability is executable or every external provider is enabled.",
			"source":                  protocol.N07,
			"correlation_id":          correlation,
			"observed_at":             now,
			"local_environment": map[string]any{
				"nucleus":               protocol.N07,
				"runtime":               runtime.Version(),
				"os":                    runtime.GOOS,
				"architecture":          runtime.GOARCH,
				"cpu_count":             runtime.NumCPU(),
				"engine_status":         e.Status(),
				"registered_operations": e.Operations(),
				"health":                e.Health(),
			},
			"native_peer_relations":      observations,
			"sara_relation":              sara,
			"external_provider_relation": external,
			"relations":                  relations,
			"fruit": map[string]any{
				"kind":                     "federated-field-discovery-snapshot",
				"correlation_id":           correlation,
				"generated_at":             now,
				"persistence_state":        "NOT_PERSISTED_BY_DISCOVERY_OPERATION",
				"reusable_in_current_flow": true,
			},
			"semantics": map[string]any{
				"discovery_is_not_execution":                                 true,
				"configured_is_not_connected":                                true,
				"declared_is_not_executable":                                 true,
				"external_providers_do_not_acquire_native_nucleus_authority": true,
				"missing_observation_is_not_proof_of_nonexistence":           true,
			},
		}
		raw, err := json.Marshal(report)
		if err != nil {
			return protocol.Result{}, fmt.Errorf("encode field discovery report: %w", err)
		}
		if len(raw) > 512<<10 {
			return protocol.Result{}, errors.New("field discovery report exceeds 512 KiB")
		}
		return protocol.Result{
			TraceID: message.TraceID, CorrelationID: correlation,
			Source: "N07.field", Target: message.Source, Status: "ok",
			Metadata: map[string]string{
				"field_overall_state":        overall,
				"field_report_json":          string(raw),
				"soul_field_snapshot_json":   string(raw),
				"soul_field_discovery_state": overall,
				"peer_count":                 fmt.Sprintf("%d", len(observations)),
			},
		}, nil
	})
}

func includeFieldState(metadata map[string]string) bool {
	value := strings.ToLower(strings.TrimSpace(metadata["include_state"]))
	return value == "true" || value == "1" || value == "yes"
}

// DecodeFieldDiscoveryReport returns a detached map for callers that need to
// inspect the JSON report without sharing mutable response state.
func DecodeFieldDiscoveryReport(raw string) (map[string]any, error) {
	var report map[string]any
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("field discovery report is empty")
	}
	if err := json.Unmarshal([]byte(raw), &report); err != nil {
		return nil, fmt.Errorf("decode field discovery report: %w", err)
	}
	return report, nil
}
