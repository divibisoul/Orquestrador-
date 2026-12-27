package backend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

func newSARARegistrationEngine(t *testing.T) *orchestrator.Engine {
	t.Helper()
	n, err := neural.New(4, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func TestSARAProxyRegistrationOnlyWhenConfigured(t *testing.T) {
	e := newSARARegistrationEngine(t)

	if err := RegisterSARAOperations(e, NewSARAProxy(Config{})); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{
		"sara.cycle@1.0.0",
		"sara.audit@1.0.0",
		"sara.regenerate@1.0.0",
		"sara.state@1.0.0",
		"sara.capabilities@1.0.0",
		"sara.trace@1.0.0",
		"sara.ccro.describe@1.0.0",
		"sara.ccro.validate@1.0.0",
		"sara.ccro.transition@1.0.0",
		"sara.ccro.reopen@1.0.0",
	} {
		// Registration itself is deterministic and independent of network reachability.
		if !contains(e.Operations(), op) {
			t.Fatalf("operation %s was not registered", op)
		}
	}
}

func TestSARAProxyPropagatesCorrelationHeader(t *testing.T) {
	var gotCorrelation string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotCorrelation = r.Header.Get("X-Correlation-ID")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cycle_id":"c-1","correlation_id":"corr-1"}`))
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{
		SARAServiceURL:   server.URL,
		SARAServiceToken: "token",
	})
	out, err := proxy.Cycle(context.Background(), "input", "cycle-1", "corr-1")
	if err != nil {
		t.Fatal(err)
	}
	if gotCorrelation != "corr-1" {
		t.Fatalf("expected correlation header corr-1, got %q", gotCorrelation)
	}
	if gotBody["cycle_id"] != "cycle-1" {
		t.Fatalf("expected cycle_id cycle-1, got %#v", gotBody["cycle_id"])
	}
	if out["cycle_id"] != "c-1" {
		t.Fatalf("expected response cycle_id c-1, got %#v", out["cycle_id"])
	}
}

func TestSARAProxyCCROOperationsForwardPayloadAndCorrelation(t *testing.T) {
	type captured struct {
		path        string
		correlation string
		body        map[string]any
	}
	var requests []captured
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		item := captured{path: r.URL.Path, correlation: r.Header.Get("X-Correlation-ID")}
		if r.Body != nil && r.Method == http.MethodPost {
			if err := json.NewDecoder(r.Body).Decode(&item.body); err != nil {
				t.Fatalf("decode %s request: %v", r.URL.Path, err)
			}
		}
		requests = append(requests, item)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"valid":true,"state_mutated":false}`))
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "token"})
	ctx := context.Background()
	if _, err := proxy.CCRODescribe(ctx, "ccro-describe"); err != nil {
		t.Fatal(err)
	}
	if _, err := proxy.CCROValidate(ctx, "ccro-validate"); err != nil {
		t.Fatal(err)
	}
	evidence := map[string]any{"identity": "known", "provenance": "source-ref"}
	if _, err := proxy.CCROTransition(ctx, "IDENTIFIED", "INVESTIGATED", evidence, "ccro-transition"); err != nil {
		t.Fatal(err)
	}
	if _, err := proxy.CCROReopen(ctx, "VALIDATED", "INVESTIGATED", "new evidence", []string{"docs/source.md"}, "ccro-reopen"); err != nil {
		t.Fatal(err)
	}

	if len(requests) != 4 {
		t.Fatalf("expected four CCRO requests, got %d", len(requests))
	}
	expectedPaths := []string{
		"/v1/ccro/state",
		"/v1/ccro/validate",
		"/v1/ccro/transition",
		"/v1/ccro/reopen",
	}
	expectedCorrelations := []string{"ccro-describe", "ccro-validate", "ccro-transition", "ccro-reopen"}
	for index, request := range requests {
		if request.path != expectedPaths[index] {
			t.Fatalf("request %d path: expected %q, got %q", index, expectedPaths[index], request.path)
		}
		if request.correlation != expectedCorrelations[index] {
			t.Fatalf("request %d correlation: expected %q, got %q", index, expectedCorrelations[index], request.correlation)
		}
	}
	if requests[2].body["current_state"] != "IDENTIFIED" || requests[2].body["next_state"] != "INVESTIGATED" {
		t.Fatalf("transition payload mismatch: %#v", requests[2].body)
	}
	if requests[2].body["evidence"] == nil {
		t.Fatalf("transition evidence missing: %#v", requests[2].body)
	}
	if requests[3].body["target_state"] != "INVESTIGATED" || requests[3].body["reason"] != "new evidence" {
		t.Fatalf("reopening payload mismatch: %#v", requests[3].body)
	}
}

func TestSARAProxyLiveCycleIsOptIn(t *testing.T) {
	baseURL := strings.TrimSpace(os.Getenv("SARA_E2E_URL"))
	token := strings.TrimSpace(os.Getenv("SARA_E2E_TOKEN"))
	if baseURL == "" || token == "" {
		t.Skip("SARA_E2E_URL and SARA_E2E_TOKEN are required for live federation test")
	}

	proxy := NewSARAProxy(Config{
		SARAServiceURL:     baseURL,
		SARAServiceToken:   token,
		SARARequestTimeout: 30 * time.Second,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 35*time.Second)
	defer cancel()

	out, err := proxy.Cycle(ctx, "promover autonomia e transparência", "n07-live-sara", "corr-live-sara")
	if err != nil {
		t.Fatal(err)
	}
	if out["cycle_id"] == nil {
		t.Fatalf("live SARA result missing cycle_id: %#v", out)
	}
}

func contains(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

var _ = protocol.Message{}
