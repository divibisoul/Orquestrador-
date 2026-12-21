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
		"sara.agent.audit@1.0.0",
		"sara.regenerate@1.0.0",
		"sara.state@1.0.0",
		"sara.capabilities@1.0.0",
		"sara.trace@1.0.0",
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

func TestSARAProxyAgentAuditPreservesCorrelationAndReport(t *testing.T) {
	var gotCorrelation string
	var gotAuthorization string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/agent/audit" {
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
		}
		gotCorrelation = r.Header.Get("X-Correlation-ID")
		gotAuthorization = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"operation":"sara.agent.audit","correlation_id":"corr-agent-audit","audit":{"state":"HEALTHY"}}`))
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "token"})
	report := map[string]any{
		"agent": map[string]any{"id": "SOUL.research", "version": "1.0.0", "nucleus": "N05"},
		"task": map[string]any{"id": "task-1", "correlation_id": "corr-agent-audit"},
		"evidence_state": "PROJECTED",
		"execution": map[string]any{"attempted": false, "success": false},
	}
	out, err := proxy.AgentAudit(context.Background(), report, "corr-agent-audit")
	if err != nil {
		t.Fatal(err)
	}
	if gotCorrelation != "corr-agent-audit" {
		t.Fatalf("expected correlation header, got %q", gotCorrelation)
	}
	if gotAuthorization != "Bearer token" {
		t.Fatalf("expected existing SARA bearer auth, got %q", gotAuthorization)
	}
	wrapped, ok := gotBody["report"].(map[string]any)
	if !ok || wrapped["agent"] == nil {
		t.Fatalf("expected report wrapper with agent details, got %#v", gotBody)
	}
	if out["correlation_id"] != "corr-agent-audit" {
		t.Fatalf("response correlation mismatch: %#v", out)
	}
}

func TestSARAAgentAuditOperationForwardsStructuredReport(t *testing.T) {
	var gotCorrelation string
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/agent/audit" {
			t.Errorf("unexpected endpoint: %s", r.URL.Path)
		}
		gotCorrelation = r.Header.Get("X-Correlation-ID")
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"operation":"sara.agent.audit","correlation_id":"corr-1","audit":{"state":"HEALTHY"}}`))
	}))
	defer server.Close()

	e := newSARARegistrationEngine(t)
	proxy := NewSARAProxy(Config{
		SARAServiceURL: server.URL,
		SARAServiceToken: "test-token",
	})
	if err := RegisterSARAOperations(e, proxy); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N01", "N07", "command", "sara.agent.audit@1.0.0", nil)
	message.Metadata = map[string]string{
		"sara_agent_report_json": `{"agent":{"id":"SOUL.research","version":"1.0.0","nucleus":"N05"},"task":{"id":"t-1","correlation_id":"corr-1"},"evidence_state":"PROJECTED","execution":{"attempted":false,"success":false}}`,
	}
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if gotCorrelation != message.CorrelationID {
		t.Fatalf("correlation header mismatch: got %q want %q", gotCorrelation, message.CorrelationID)
	}
	report, ok := gotBody["report"].(map[string]any)
	if !ok || report["agent"] == nil {
		t.Fatalf("agent report wrapper missing: %#v", gotBody)
	}
	if !strings.Contains(result.Metadata["sara_result_json"], "HEALTHY") {
		t.Fatalf("SARA result was not propagated through N07: %#v", result.Metadata)
	}
}

func TestSpecialistAuditQuarantinesAgentAndBlocksNewPlans(t *testing.T) {
	oldCatalogPath := os.Getenv("SOUL_SPECIALIST_AGENT_CATALOG")
	if err := os.Setenv("SOUL_SPECIALIST_AGENT_CATALOG", "../integrations/specialist-agent-profiles.json"); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if oldCatalogPath == "" { _ = os.Unsetenv("SOUL_SPECIALIST_AGENT_CATALOG") } else { _ = os.Setenv("SOUL_SPECIALIST_AGENT_CATALOG", oldCatalogPath) }
	}()

	const reportHash = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	var gotCorrelation string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/agent/audit" {
			t.Errorf("unexpected SARA endpoint: %s", r.URL.Path)
		}
		gotCorrelation = r.Header.Get("X-Correlation-ID")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"operation":"sara.agent.audit","correlation_id":"corr-agent-1","audit":{"agent_id":"SOUL.research","nucleus":"N05","correlation_id":"corr-agent-1","state":"QUARANTINED","report_hash":"`+reportHash+`","findings":[{"code":"UNAUTHORIZED_TOOL_EXECUTION"}]}}`))
	}))
	defer server.Close()

	e := newSARARegistrationEngine(t)
	if err := orchestrator.RegisterSpecialistAgentOperations(e); err != nil {
		t.Fatal(err)
	}
	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "test-token"})
	if err := RegisterSARAOperations(e, proxy); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage(protocol.N01, protocol.N07, "command", "soul.specialists.audit@1.0.0", nil)
	message.CorrelationID = "corr-agent-1"
	message.Metadata = map[string]string{
		"sara_agent_report_json": `{"agent":{"id":"SOUL.research","version":"1.0.0","nucleus":"N05"},"task":{"id":"task-audit-1","correlation_id":"corr-agent-1"},"evidence_state":"REAL","execution":{"attempted":true,"success":true,"evidence_ref":"artifact://run-1"}}`,
	}
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if gotCorrelation != "corr-agent-1" {
		t.Fatalf("SARA correlation header mismatch: %q", gotCorrelation)
	}
	if !strings.Contains(result.Metadata["sara_result_json"], "QUARANTINED") ||
		!strings.Contains(result.Metadata["sara_result_json"], "PROCESS_LOCAL_ONLY") {
		t.Fatalf("composite audit did not apply supervisor state: %#v", result.Metadata)
	}

	// A later HEALTHY audit must not clear quarantine without the explicit
	// human-approved recovery workflow.
	healthyMessage := protocol.NewMessage(protocol.N01, protocol.N07, "command", orchestrator.SpecialistApplyAuditOperation, nil)
	healthyMessage.CorrelationID = "corr-agent-recheck"
	healthyMessage.Metadata = map[string]string{
		"sara_result_json": `{"correlation_id":"corr-agent-recheck","audit":{"agent_id":"SOUL.research","nucleus":"N05","correlation_id":"corr-agent-recheck","state":"HEALTHY","report_hash":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","findings":[]}}`,
	}
	if _, err := e.Submit(context.Background(), healthyMessage); err != nil {
		t.Fatalf("subsequent healthy report should be accepted as evidence but not clear quarantine: %v", err)
	}

	planMessage := protocol.NewMessage(protocol.N01, protocol.N07, "command", orchestrator.SpecialistPlanOperation, nil)
	planMessage.CorrelationID = "corr-new-plan"
	planMessage.Metadata = map[string]string{
		"objective": "A tarefa deve ser bloqueada após quarentena",
		"tasks_json": `[{"taskId":"retry-research","agentId":"SOUL.research"}]`,
	}
	if _, err := e.Submit(context.Background(), planMessage); err == nil ||
		!strings.Contains(err.Error(), "SPECIALIST_AGENT_NOT_ELIGIBLE") {
		t.Fatalf("quarantined specialist was not blocked from planning: %v", err)
	}

	statusMessage := protocol.NewMessage(protocol.N01, protocol.N07, "command", orchestrator.SpecialistStatusOperation, nil)
	statusResult, err := e.Submit(context.Background(), statusMessage)
	if err != nil { t.Fatal(err) }
	var statusEnvelope struct {
		Statuses []orchestrator.SpecialistAgentStatus `json:"statuses"`
	}
	if err := json.Unmarshal([]byte(statusResult.Metadata["specialist_statuses_json"]), &statusEnvelope); err != nil {
		t.Fatal(err)
	}
	foundQuarantine := false
	for _, status := range statusEnvelope.Statuses {
		if status.AgentID == "SOUL.research" {
			foundQuarantine = status.HealthState == "QUARANTINED" && status.RecoveryRequired
		}
	}
	if !foundQuarantine { t.Fatal("supervisor status did not retain quarantine") }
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
