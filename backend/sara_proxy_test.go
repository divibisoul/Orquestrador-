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
		"sara.continuity.record@1.0.0",
		"sara.continuity.recover@1.0.0",
		"sara.continuity.status@1.0.0",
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

func TestSARAProxyContinuityEndpointsPreserveScopeAndCorrelation(t *testing.T) {
	var recordBody map[string]any
	var recoverBody map[string]any
	var gotRecordCorrelation, gotRecoverCorrelation string
	var gotAuthorization string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuthorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/continuity/record":
			gotRecordCorrelation = r.Header.Get("X-Correlation-ID")
			if err := json.NewDecoder(r.Body).Decode(&recordBody); err != nil {
				t.Fatalf("decode record request: %v", err)
			}
			_, _ = w.Write([]byte(`{"record":{"record_id":"task-1","revision":1},"durability_state":"FILE_PERSISTED_NOT_RESTART_VERIFIED"}`))
		case "/v1/continuity/recover":
			gotRecoverCorrelation = r.Header.Get("X-Correlation-ID")
			if err := json.NewDecoder(r.Body).Decode(&recoverBody); err != nil {
				t.Fatalf("decode recover request: %v", err)
			}
			_, _ = w.Write([]byte(`{"records":[{"record_id":"task-1"}],"recovered_count":1,"integrity_verified":true}`))
		case "/v1/continuity/status":
			_, _ = w.Write([]byte(`{"continuity":{"records":1,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	record, err := proxy.ContinuityRecord(context.Background(), map[string]any{
		"record_id": "task-1", "scope_user": "user-scope", "scope_agent": "SOUL.N07",
	}, true, "corr-record-1")
	if err != nil {
		t.Fatal(err)
	}
	if record["durability_state"] != "FILE_PERSISTED_NOT_RESTART_VERIFIED" {
		t.Fatalf("unexpected record durability: %#v", record)
	}
	if gotRecordCorrelation != "corr-record-1" || gotAuthorization != "Bearer sara-token" {
		t.Fatalf("record headers lost: correlation=%q authorization=%q", gotRecordCorrelation, gotAuthorization)
	}
	if recordBody["require_durable"] != true || recordBody["record"].(map[string]any)["record_id"] != "task-1" {
		t.Fatalf("record body lost required scope or durability: %#v", recordBody)
	}

	recovered, err := proxy.ContinuityRecover(context.Background(), "user-scope", "SOUL.N07", false, "", 20, "corr-recover-1")
	if err != nil {
		t.Fatal(err)
	}
	if gotRecoverCorrelation != "corr-recover-1" {
		t.Fatalf("recover correlation lost: %q", gotRecoverCorrelation)
	}
	if recoverBody["scope_user"] != "user-scope" || recoverBody["scope_agent"] != "SOUL.N07" || recovered["integrity_verified"] != true {
		t.Fatalf("recovery scope or integrity missing: body=%#v result=%#v", recoverBody, recovered)
	}

	status, err := proxy.ContinuityStatus(context.Background(), "corr-status-1")
	if err != nil {
		t.Fatal(err)
	}
	if status["continuity"] == nil {
		t.Fatalf("continuity status payload missing: %#v", status)
	}
}

func TestSARAContinuityOperationsEnforceTrustedDeploymentScope(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "trusted-agent")

	var recordBody, recoverBody map[string]any
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/continuity/record":
			if err := json.NewDecoder(r.Body).Decode(&recordBody); err != nil {
				t.Fatalf("decode record request: %v", err)
			}
			_, _ = w.Write([]byte(`{"record":{"record_id":"task-1","revision":1},"durability_state":"PROCESS_LOCAL_NOT_DURABLE"}`))
		case "/v1/continuity/recover":
			if err := json.NewDecoder(r.Body).Decode(&recoverBody); err != nil {
				t.Fatalf("decode recovery request: %v", err)
			}
			_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user","scope_agent":"trusted-agent"},"records":[],"recovered_count":0,"total_count":0,"offset":0,"limit":20,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"integrity_verified":true,"durability_state":"PROCESS_LOCAL_NOT_DURABLE"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	e := newSARARegistrationEngine(t)
	defer e.Shutdown(context.Background())
	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	if err := RegisterSARAOperations(e, proxy); err != nil {
		t.Fatal(err)
	}

	_, err := e.Execute(context.Background(), "sara.continuity.record@1.0.0", nil, map[string]string{
		"sara_record_json":     `{"record_id":"task-1","scope_user":"attacker-user","scope_agent":"attacker-agent","title":"task","source":"test","next_action":"continue","completion_condition":"done","last_confirmed_state":{"stage":"open"}}`,
		"sara_require_durable": "false",
	})
	if err != nil {
		t.Fatal(err)
	}
	stored := recordBody["record"].(map[string]any)
	if stored["scope_user"] != "trusted-user" || stored["scope_agent"] != "trusted-agent" {
		t.Fatalf("record handler trusted caller-selected scope: %#v", stored)
	}
	if stored["source"] != "N07:sara.continuity.record@1.0.0" || stored["scope_user_provenance"] != "TRUSTED_DEPLOYMENT_CONFIGURATION" {
		t.Fatalf("record provenance was not derived from N07 execution: %#v", stored)
	}
	if len(stored["scope_user_history"].([]any)) != 1 || len(stored["scope_agent_history"].([]any)) != 1 {
		t.Fatalf("caller scope claims were not preserved as history: %#v", stored)
	}

	_, err = e.Execute(context.Background(), "sara.continuity.recover@1.0.0", nil, map[string]string{
		"sara_scope_user":  "attacker-user",
		"sara_scope_agent": "attacker-agent",
	})
	if err != nil {
		t.Fatal(err)
	}
	if recoverBody["scope_user"] != "trusted-user" || recoverBody["scope_agent"] != "trusted-agent" {
		t.Fatalf("recovery handler trusted caller-selected scope: %#v", recoverBody)
	}

	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	_, err = e.Execute(context.Background(), "sara.continuity.recover@1.0.0", nil, map[string]string{
		"sara_scope_user":  "attacker-user",
		"sara_scope_agent": "attacker-agent",
	})
	if err == nil || !strings.Contains(err.Error(), "CONTINUITY_SCOPE_NOT_CONFIGURED") {
		t.Fatalf("unconfigured deployment scope must fail closed: %v", err)
	}
	if requests != 2 {
		t.Fatalf("unconfigured scope must not reach SARA: requests=%d", requests)
	}
}

func TestSARACycleMarksCallerSuppliedSnapshotsUnverified(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/cycle" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode cycle request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cycle_id":"cycle-unverified-context"}`))
	}))
	defer server.Close()

	e := newSARARegistrationEngine(t)
	defer e.Shutdown(context.Background())
	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	if err := RegisterSARAOperations(e, proxy); err != nil {
		t.Fatal(err)
	}
	_, err := e.Execute(context.Background(), "sara.cycle@1.0.0", nil, map[string]string{
		"sara_input":        "audit untrusted context",
		"sara_context_json": `{"soul_field_snapshot":{"overall_state":"COMPLETE"},"continuity_recovery":{"recovered_count":999}}`,
	})
	if err != nil {
		t.Fatal(err)
	}
	contextPayload := gotBody["context"].(map[string]any)
	if contextPayload["request_context_provenance"] != "CALLER_SUPPLIED_UNVERIFIED" ||
		contextPayload["soul_field_snapshot_provenance"] != "CALLER_SUPPLIED_UNVERIFIED" ||
		contextPayload["continuity_recovery_provenance"] != "CALLER_SUPPLIED_UNVERIFIED" {
		t.Fatalf("caller-provided context was not explicitly marked unverified: %#v", contextPayload)
	}
}

func TestSARAProxyCycleOperationPassesFederatedContext(t *testing.T) {
	var gotBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/cycle" {
			http.NotFound(w, r)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode cycle request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"cycle_id":"cycle-federated-1","federated_context_hash":"hash-1"}`))
	}))
	defer server.Close()

	e := newSARARegistrationEngine(t)
	defer e.Shutdown(context.Background())
	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	if err := RegisterSARAOperations(e, proxy); err != nil {
		t.Fatal(err)
	}
	result, err := e.Execute(context.Background(), "sara.cycle@1.0.0", nil, map[string]string{
		"sara_input":                     "revisar o campo federado",
		"sara_context_json":              `{"request_context":{"purpose":"field integration"},"soul_field_snapshot":{"overall_state":"STALE"},"continuity_recovery":{"recovered_count":0}}`,
		"continuity_recovery_json":       `{"recovered_count":2,"records":[{"record_id":"task-1"}]}`,
		"continuity_recovery_provenance": "N07_PREFLIGHT_RECOVERY",
		"soul_field_snapshot_json":       `{"overall_state":"COMPLETE","native_peer_relations":[{"peer":"N01"}]}`,
		"soul_field_snapshot_provenance": "N07_PREFLIGHT_DISCOVERY",
		"correlation_id":                 "corr-cycle-field-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	contextPayload, ok := gotBody["context"].(map[string]any)
	if !ok || contextPayload["request_context"] == nil || contextPayload["soul_field_snapshot"] == nil || contextPayload["continuity_recovery"] == nil {
		t.Fatalf("federated field and recovered continuity context were not passed to SARA: %#v", gotBody)
	}
	fieldSnapshot := contextPayload["soul_field_snapshot"].(map[string]any)
	if contextPayload["soul_field_snapshot_provenance"] != "N07_PREFLIGHT_DISCOVERY" ||
		contextPayload["continuity_recovery_provenance"] != "N07_PREFLIGHT_RECOVERY" {
		t.Fatalf("verified field/recovery provenance missing: %#v", contextPayload)
	}
	if fieldSnapshot["overall_state"] != "COMPLETE" {
		t.Fatalf("field snapshot was not reintegrated into SARA context: %#v", fieldSnapshot)
	}
	fieldHistory := contextPayload["soul_field_snapshot_history"].([]any)
	if len(fieldHistory) != 1 || fieldHistory[0].(map[string]any)["overall_state"] != "STALE" {
		t.Fatalf("previous field snapshot was overwritten instead of preserved: %#v", fieldHistory)
	}
	continuity := contextPayload["continuity_recovery"].(map[string]any)
	if continuity["recovered_count"] != float64(2) {
		t.Fatalf("continuity recovery was not reintegrated into SARA context: %#v", continuity)
	}
	continuityHistory := contextPayload["continuity_recovery_history"].([]any)
	if len(continuityHistory) != 1 || continuityHistory[0].(map[string]any)["recovered_count"] != float64(0) {
		t.Fatalf("previous continuity recovery was overwritten instead of preserved: %#v", continuityHistory)
	}
	if result.Metadata["sara_transport"] != "HTTP" {
		t.Fatalf("SARA operation result missing transport provenance: %#v", result)
	}
}

func TestSARAProxyContinuityRecoverAllFollowsEveryPage(t *testing.T) {
	var offsets []float64
	var snapshots []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/continuity/recover" {
			http.NotFound(w, r)
			return
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode recovery page: %v", err)
		}
		offset := body["offset"].(float64)
		offsets = append(offsets, offset)
		snapshot, _ := body["snapshot_at"].(string)
		snapshots = append(snapshots, snapshot)
		w.Header().Set("Content-Type", "application/json")
		if offset == 0 {
			_, _ = w.Write([]byte(`{"scope":{"scope_user":"user-scope","scope_agent":"SOUL.N07"},"records":[{"record_id":"task-1"},{"record_id":"task-2"}],"recovered_count":2,"total_count":3,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":true,"next_offset":2,"integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
			return
		}
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"user-scope","scope_agent":"SOUL.N07"},"records":[{"record_id":"task-3"}],"recovered_count":1,"total_count":3,"offset":2,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	result, err := proxy.ContinuityRecoverAll(context.Background(), "user-scope", "SOUL.N07", false, "", "corr-recover-all")
	if err != nil {
		t.Fatal(err)
	}
	if len(offsets) != 2 || offsets[0] != 0 || offsets[1] != 2 {
		t.Fatalf("pagination did not follow next_offset: %#v", offsets)
	}
	if len(snapshots) != 2 || snapshots[0] != "" || snapshots[1] != "2026-12-26T01:00:00Z" {
		t.Fatalf("pagination did not preserve the first-page snapshot cursor: %#v", snapshots)
	}
	records := result["records"].([]any)
	if len(records) != 3 || result["recovered_count"] != 3 || result["total_count"] != 3 || result["truncated"] != false || result["recovery_complete"] != true {
		t.Fatalf("recovery was returned without complete pagination: %#v", result)
	}
}

func TestSARAProxyContinuityRecoverAllRejectsMissingPaginationEvidence(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"user-scope","scope_agent":"SOUL.N07"},"records":[{"record_id":"task-1"}],"recovered_count":1,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
	}))
	defer server.Close()

	proxy := NewSARAProxy(Config{SARAServiceURL: server.URL, SARAServiceToken: "sara-token"})
	if _, err := proxy.ContinuityRecoverAll(context.Background(), "user-scope", "SOUL.N07", false, "", "corr-incomplete-recovery"); err == nil {
		t.Fatal("recovery must not treat a page without total_count/truncated as complete")
	}
}
