//go:build integration

package mesh

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func requiredEnv(t *testing.T, key string) string {
	t.Helper()
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		t.Fatalf("REAL_MESH_E2E_BLOCKED: required environment variable %s is not configured", key)
	}
	return value
}

func advertisedCapability(description map[string]any, capability string) bool {
	capability = strings.SplitN(strings.TrimSpace(capability), "@", 2)[0]
	for _, key := range []string{"executableCapabilities", "declaredCapabilities", "capabilities"} {
		raw, ok := description[key]
		if !ok {
			if nested, ok := description["payload"].(map[string]any); ok {
				raw = nested[key]
			}
		}
		switch items := raw.(type) {
		case []any:
			for _, item := range items {
				switch value := item.(type) {
				case string:
					if strings.SplitN(strings.TrimSpace(value), "@", 2)[0] == capability {
						return true
					}
				case map[string]any:
					if id, _ := value["id"].(string); strings.TrimSpace(id) == capability {
						return true
					}
				}
			}
		case []string:
			for _, value := range items {
				if strings.SplitN(strings.TrimSpace(value), "@", 2)[0] == capability {
					return true
				}
			}
		}
	}
	return false
}

func TestN07FederatesToRealN04N05N06NativeCapabilities(t *testing.T) {
	requiredEnv(t, "SOUL_MESH_HMAC_SECRET")
	for _, nucleus := range []string{"N04", "N05", "N06"} {
		requiredEnv(t, "SOUL_MESH_"+nucleus+"_URL")
	}

	client, err := NewPeerClient(&http.Client{Timeout: 15 * time.Second})
	if err != nil {
		t.Fatalf("peer client initialization failed: %v", err)
	}

	cases := []struct {
		nucleus    string
		capability string
		payload    map[string]any
		validate   func(t *testing.T, payload map[string]any)
	}{
		{
			nucleus:    "N04",
			capability: "core.health",
			payload:    map[string]any{"probe": "phase1", "requestedBy": "N07"},
		},
		{
			nucleus:    "N05",
			capability: "core.health",
			payload:    map[string]any{"probe": "phase1", "requestedBy": "N07"},
		},
		{
			nucleus:    "N06",
			capability: "support.mesh",
			payload:    map[string]any{"probe": "phase1", "requestedBy": "N07"},
			validate: func(t *testing.T, payload map[string]any) {
				t.Helper()
				accepted, ok := payload["accepted"].(bool)
				if !ok || !accepted {
					t.Fatalf("N06 support.mesh did not return native acceptance: %#v", payload)
				}
			},
		},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(fmt.Sprintf("%s_%s", tc.nucleus, strings.ReplaceAll(tc.capability, ".", "_")), func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			describeCorrelation := fmt.Sprintf("phase1-n07-%s-describe", strings.ToLower(tc.nucleus))
			description, err := client.CallWithCorrelation(ctx, tc.nucleus, "mesh.describe", map[string]any{"from": "N07"}, describeCorrelation)
			if err != nil {
				t.Fatalf("REAL_MESH_DISCOVERY_FAILED nucleus=%s correlation=%s: %v", tc.nucleus, describeCorrelation, err)
			}
			if !advertisedCapability(description, tc.capability) {
				t.Fatalf("REAL_MESH_CAPABILITY_NOT_ADVERTISED nucleus=%s capability=%s description=%#v", tc.nucleus, tc.capability, description)
			}

			correlation := fmt.Sprintf("phase1-n07-%s", strings.ToLower(tc.nucleus))
			result, err := client.CallWithCorrelation(ctx, tc.nucleus, tc.capability, tc.payload, correlation)
			if err != nil {
				t.Fatalf("REAL_MESH_EXECUTION_FAILED nucleus=%s capability=%s correlation=%s: %v", tc.nucleus, tc.capability, correlation, err)
			}
			if got, _ := result["correlationId"].(string); got != correlation {
				t.Fatalf("REAL_MESH_CORRELATION_MISMATCH nucleus=%s expected=%s got=%q", tc.nucleus, correlation, got)
			}
			if got, _ := result["source"].(string); got != tc.nucleus {
				t.Fatalf("REAL_MESH_SOURCE_MISMATCH nucleus=%s got=%q", tc.nucleus, got)
			}
			if got, _ := result["target"].(string); got != "N07" {
				t.Fatalf("REAL_MESH_TARGET_MISMATCH nucleus=%s got=%q", tc.nucleus, got)
			}

			payload, ok := result["payload"].(map[string]any)
			if !ok {
				t.Fatalf("REAL_MESH_PAYLOAD_MISSING nucleus=%s result=%#v", tc.nucleus, result)
			}
			if tc.validate != nil {
				tc.validate(t, payload)
			}
		})
	}
}

func TestN07AllSixPeersReachableConcurrently(t *testing.T) {
	requiredEnv(t, "SOUL_MESH_HMAC_SECRET")
	nuclei := []string{"N01", "N02", "N03", "N04", "N05", "N06"}
	for _, nucleus := range nuclei {
		requiredEnv(t, "SOUL_MESH_"+nucleus+"_URL")
	}

	client, err := NewPeerClient(&http.Client{Timeout: 20 * time.Second})
	if err != nil {
		t.Fatalf("peer client initialization failed: %v", err)
	}

	type peerResult struct {
		nucleus   string
		startedAt time.Time
		endedAt   time.Time
		err       error
	}
	start := make(chan struct{})
	results := make(chan peerResult, len(nuclei))
	var wg sync.WaitGroup

	for _, nucleus := range nuclei {
		nucleus := nucleus
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			startedAt := time.Now()
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()

			correlation := fmt.Sprintf("gate10-n07-%s-%d", strings.ToLower(nucleus), startedAt.UnixNano())
			response, callErr := client.CallWithCorrelation(
				ctx,
				nucleus,
				"mesh.health",
				map[string]any{"probe": "gate10-six-peer-concurrent-health", "requestedBy": "N07"},
				correlation,
			)
			endedAt := time.Now()

			if callErr == nil {
				if got, _ := response["source"].(string); got != nucleus {
					callErr = fmt.Errorf("source mismatch: expected=%s got=%v", nucleus, response["source"])
				} else if got, _ := response["target"].(string); got != "N07" {
					callErr = fmt.Errorf("target mismatch: expected=N07 got=%v", response["target"])
				} else if got, _ := response["correlationId"].(string); got != correlation {
					callErr = fmt.Errorf("correlation mismatch: expected=%s got=%v", correlation, response["correlationId"])
				} else if got, _ := response["contractVersion"].(string); got != "1.1.0" {
					callErr = fmt.Errorf("contract version mismatch: expected=1.1.0 got=%v", response["contractVersion"])
				} else {
					payload, ok := response["payload"].(map[string]any)
					if !ok {
						callErr = fmt.Errorf("health payload missing: %#v", response["payload"])
					} else {
						healthy, _ := payload["ok"].(bool)
						status, _ := payload["status"].(string)
						if !healthy || status != "online" {
							callErr = fmt.Errorf("health not online: %#v", payload)
						}
					}
				}
			}

			results <- peerResult{nucleus: nucleus, startedAt: startedAt, endedAt: endedAt, err: callErr}
		}()
	}

	close(start)
	wg.Wait()
	close(results)

	failures := make([]string, 0)
	var latestStart time.Time
	var earliestEnd time.Time
	passed := 0
	for result := range results {
		if result.err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", result.nucleus, result.err))
			continue
		}
		passed++
		if result.startedAt.After(latestStart) {
			latestStart = result.startedAt
		}
		if earliestEnd.IsZero() || result.endedAt.Before(earliestEnd) {
			earliestEnd = result.endedAt
		}
	}
	if len(failures) > 0 {
		t.Fatalf("GATE10_SIX_PEER_HEALTH_FAILED passed=%d/%d errors=%s", passed, len(nuclei), strings.Join(failures, " | "))
	}
	if !latestStart.Before(earliestEnd) {
		t.Fatalf("GATE10_NOT_CONCURRENT: latestStart=%s earliestEnd=%s", latestStart.Format(time.RFC3339Nano), earliestEnd.Format(time.RFC3339Nano))
	}

	t.Logf("GATE10_SIX_PEER_CONCURRENT_HEALTH_PASS peers=%s count=%d overlap=%s authenticatedResponses=6", strings.Join(nuclei, ","), passed, earliestEnd.Sub(latestStart))
}
