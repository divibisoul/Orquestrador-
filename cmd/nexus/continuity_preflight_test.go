package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/divibisoul/Orquestrador-/backend"
	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

func newContinuityPreflightEngine(t *testing.T) *orchestrator.Engine {
	t.Helper()
	n, err := neural.New(4, 0.01)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	e, err := orchestrator.New(n, c, supergpu.New(nil))
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func continuitySARAProxy(serverURL string) *backend.SARAProxy {
	return backend.NewSARAProxy(backend.Config{
		SARAServiceURL:   serverURL,
		SARAServiceToken: "continuity-test-token",
	})
}

func TestContinuityPreflightRecoversBeforeHandler(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")

	var gotScope map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/continuity/recover" {
			http.NotFound(w, r)
			return
		}
		if r.Header.Get("Authorization") != "Bearer continuity-test-token" {
			t.Errorf("SARA bearer token not propagated")
		}
		if r.Header.Get("X-Correlation-ID") != "corr-preflight-1" {
			t.Errorf("correlation id not propagated: %q", r.Header.Get("X-Correlation-ID"))
		}
		if err := json.NewDecoder(r.Body).Decode(&gotScope); err != nil {
			t.Errorf("decode recovery request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":2,"total_count":2,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"records":[{"record_id":"task-1"},{"record_id":"task-2"}],"integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.work@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "RECOVERED_NOT_RESTART_VERIFIED" {
			t.Fatalf("handler did not receive recovered state: %#v", message.Metadata)
		}
		var recovered map[string]any
		if err := json.Unmarshal([]byte(message.Metadata["continuity_recovery_json"]), &recovered); err != nil {
			t.Fatalf("recovered context missing or invalid: %v", err)
		}
		if recovered["recovered_count"] != float64(2) {
			t.Fatalf("unexpected recovered task count: %#v", recovered)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.work@1.0.0", nil)
	message.CorrelationID = "corr-preflight-1"
	message.Metadata["continuity_scope_user"] = "attacker-selected-scope"
	message.Metadata["continuity_scope_agent"] = "ATTACKER.AGENT"
	message.Metadata["soul_field_snapshot_json"] = `{"overall_state":"FAKE"}`
	message.Metadata["continuity_recovery_json"] = `{"recovered_count":999}`
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata["continuity_preflight_state"] != "RECOVERED_NOT_RESTART_VERIFIED" {
		t.Fatalf("preflight state missing from result: %#v", result.Metadata)
	}
	if gotScope["scope_user"] != "trusted-user-scope" || gotScope["scope_agent"] != "SOUL.N07" {
		t.Fatalf("recovery scope was not preserved: %#v", gotScope)
	}
}

func TestContinuityPreflightRequiresPersistentStorageWhenRequired(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":0,"total_count":0,"offset":0,"limit":100,"truncated":false,"next_offset":null,"snapshot_at":"2026-12-26T01:00:00Z","records":[],"integrity_verified":true,"durability_state":"PROCESS_LOCAL_NOT_DURABLE"}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("test.continuity.durable@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.durable@1.0.0", nil)
	message.Metadata["continuity_scope_user"] = "trusted-user-scope"
	message.Metadata["continuity_scope_agent"] = "SOUL.N07"
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" {
		t.Fatalf("non-durable memory must block required preflight: result=%+v err=%v", result, err)
	}
	if handlerCalled {
		t.Fatal("handler executed without durable continuity")
	}
}

func TestContinuityPreflightBlocksFileBackedNotRestartVerifiedWhenRequired(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":0,"total_count":0,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"records":[],"integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("test.continuity.restart-required@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.restart-required@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" || handlerCalled {
		t.Fatalf("file-backed but restart-unverified continuity must block required work: result=%+v err=%v called=%v", result, err, handlerCalled)
	}
}

func TestContinuityPreflightBlocksMissingDurabilityStateWhenRequired(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":0,"total_count":0,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"records":[],"integrity_verified":true}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("test.continuity.unknown-durability@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.unknown-durability@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" || handlerCalled {
		t.Fatalf("unknown durability must block required work: result=%+v err=%v called=%v", result, err, handlerCalled)
	}
}

func TestContinuityPrefixBypassRequiresInternalN07SourceAndTarget(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy("http://127.0.0.1:1")); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("sara.continuity.external@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "sara.continuity.external@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" || handlerCalled {
		t.Fatalf("external continuity-prefixed operation bypassed required preflight: result=%+v err=%v called=%v", result, err, handlerCalled)
	}
}

func TestContinuityLifecycleRequiresSARAProxy(t *testing.T) {
	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, nil); err == nil {
		t.Fatal("nil SARA proxy must be rejected at registration")
	}
}

func TestContinuityPreflightRejectsDurableLabelWithoutProof(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":0,"total_count":0,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"records":[],"integrity_verified":true,"durability_state":"DURABLE_VERIFIED"}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("test.continuity.durable-without-proof@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.durable-without-proof@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" || handlerCalled {
		t.Fatalf("durable label without evidence-bound proof must block: result=%+v err=%v called=%v", result, err, handlerCalled)
	}
}

func TestContinuityPreflightAcceptsDurabilityOnlyWithCompleteProof(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-user-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07"},"recovered_count":0,"total_count":0,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"records":[],"integrity_verified":true,"snapshot_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","durability_state":"DURABLE_VERIFIED","durability_proof":{"scope_user":"trusted-user-scope","scope_agent":"SOUL.N07","write_readback_verified":true,"restart_recovery_verified":true,"restore_verified":true,"integrity_verified":true,"snapshot_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","verified_at":"2026-12-27T00:00:00Z","source_commit":"0123456789abcdef0123456789abcdef01234567","test_run_ref":"sara-ci-run-123","verification_ref":"restore-proof-123"}}`))
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.durable-with-proof@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "RECOVERED_DURABLE_VERIFIED" {
			t.Fatalf("verified durability state missing: %#v", message.Metadata)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.durable-with-proof@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err != nil || result.Status != "ok" {
		t.Fatalf("complete durability proof should pass preflight: result=%+v err=%v", result, err)
	}
}

func TestContinuityPreflightMarksUnscopedRequestsWithoutInventingIdentity(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		http.Error(w, "unexpected", http.StatusInternalServerError)
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.unscoped@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "UNSCOPED" {
			t.Fatalf("unscoped state not visible to handler: %#v", message.Metadata)
		}
		if _, exists := message.Metadata["continuity_scope_user"]; exists {
			t.Fatalf("untrusted scope leaked past preflight: %#v", message.Metadata)
		}
		if _, exists := message.Metadata["continuity_scope_agent"]; exists {
			t.Fatalf("untrusted agent scope leaked past preflight: %#v", message.Metadata)
		}
		if _, exists := message.Metadata["soul_field_snapshot_json"]; exists {
			t.Fatalf("caller-supplied field snapshot was not stripped: %#v", message.Metadata)
		}
		if _, exists := message.Metadata["continuity_recovery_json"]; exists {
			t.Fatalf("caller-supplied recovery was not stripped: %#v", message.Metadata)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.unscoped@1.0.0", nil)
	message.Metadata["continuity_scope_user"] = "attacker-selected-scope"
	message.Metadata["continuity_scope_agent"] = "ATTACKER.AGENT"
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if requests != 0 || result.Metadata["continuity_preflight_state"] != "UNSCOPED" {
		t.Fatalf("unscoped request must not query or invent a user: requests=%d metadata=%#v", requests, result.Metadata)
	}
}

func TestContinuityPreflightBlocksRequiredUnscopedRequest(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, backend.NewSARAProxy(backend.Config{})); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.scope-required@1.0.0", nil)
	message.Metadata["continuity_scope_user"] = "attacker-selected-scope"
	message.Metadata["continuity_scope_agent"] = "ATTACKER.AGENT"
	if err := e.Register("test.continuity.scope-required@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		t.Fatal("handler must not execute without required scope")
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" {
		t.Fatalf("required unscoped request must be blocked: result=%+v err=%v", result, err)
	}
}

func TestContinuityPreflightSkipMetadataCannotBeForged(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, backend.NewSARAProxy(backend.Config{})); err != nil {
		t.Fatal(err)
	}
	handlerCalled := false
	if err := e.Register("test.continuity.forged-skip@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		handlerCalled = true
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.forged-skip@1.0.0", nil)
	message.Metadata["continuity_preflight_skip"] = "true"
	result, err := e.Submit(context.Background(), message)
	if err == nil || result.Status != "blocked" || handlerCalled {
		t.Fatalf("caller-forged skip metadata bypassed required preflight: result=%+v err=%v called=%v", result, err, handlerCalled)
	}
}

func TestContinuityOperationsBypassRecursivePreflight(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "true")
	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, backend.NewSARAProxy(backend.Config{})); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("sara.continuity.recover@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "SKIPPED_INTERNAL_CONTINUITY_OPERATION" {
			t.Fatalf("internal recovery did not bypass recursive preflight: %#v", message.Metadata)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	message := protocol.NewMessage("N07", "N07", "command", "sara.continuity.recover@1.0.0", nil)
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata["continuity_preflight_state"] != "SKIPPED_INTERNAL_CONTINUITY_OPERATION" {
		t.Fatalf("skip evidence missing: %#v", result.Metadata)
	}
}

func TestContinuityPostflightPersistsSuppliedCheckpoint(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "trusted-postflight-user")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "trusted-postflight-agent")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")
	t.Setenv("SOUL_FIELD_DISCOVERY_REQUIRED", "true")

	var storedBody map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/continuity/recover":
			_, _ = w.Write([]byte(`{"scope":{"scope_user":"trusted-postflight-user","scope_agent":"trusted-postflight-agent"},"records":[{"record_id":"recovered-task"}],"recovered_count":1,"total_count":1,"offset":0,"limit":100,"snapshot_at":"2026-12-26T01:00:00Z","truncated":false,"next_offset":null,"integrity_verified":true,"durability_state":"FILE_BACKED_NOT_RESTART_VERIFIED"}`))
		case "/v1/continuity/record":
			if err := json.NewDecoder(r.Body).Decode(&storedBody); err != nil {
				t.Errorf("decode continuity checkpoint: %v", err)
			}
			_, _ = w.Write([]byte(`{"record":{"record_id":"task-checkpoint","revision":1},"durability_state":"FILE_PERSISTED_NOT_RESTART_VERIFIED"}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := e.Register(orchestrator.FieldDiscoveryOperation, func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["continuity_preflight_state"] != "SKIPPED_INTERNAL_CONTINUITY_OPERATION" {
			t.Fatalf("internal field discovery did not carry the private recursion guard: %#v", message.Metadata)
		}
		return protocol.Result{
			Status: "ok",
			Metadata: map[string]string{
				"field_overall_state": "COMPLETE",
				"field_report_json":   `{"overall_state":"COMPLETE","native_peer_relations":[{"peer":"N01"}]}`,
			},
		}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := registerContinuityLifecycle(e, continuitySARAProxy(server.URL)); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.continuity.checkpoint@1.0.0", func(context.Context, protocol.Message) (protocol.Result, error) {
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.continuity.checkpoint@1.0.0", nil)
	message.CorrelationID = "corr-checkpoint-1"
	message.Metadata["continuity_scope_user"] = "attacker-selected-scope"
	message.Metadata["continuity_scope_agent"] = "ATTACKER.AGENT"
	message.Metadata["continuity_relation_id"] = "relation-user-agent-field-1"
	message.Metadata["soul_field_snapshot_json"] = `{"overall_state":"FAKE"}`
	message.Metadata["soul_field_snapshot_provenance"] = "N07_PREFLIGHT_DISCOVERY"
	message.Metadata["continuity_recovery_json"] = `{"recovered_count":999}`
	message.Metadata["continuity_recovery_provenance"] = "N07_PREFLIGHT_RECOVERY"
	message.Metadata["continuity_record_require_durable"] = "false"
	message.Metadata["continuity_record_json"] = `{"record_id":"task-checkpoint","scope_user":"attacker-record-scope","scope_agent":"ATTACKER.RECORD","source":"CALLER-SOURCE","source_ref":"caller-ref","correlation_id":"caller-correlation","relation_id":"caller-relation","title":"Checkpoint field integration","last_confirmed_state":{"stage":"discovery"},"next_action":"verify SARA recovery","completion_condition":"recovery test passes","relation_context":{"participants":[{"id":"attacker","role":"user"}],"n07_operation":"fake.operation","correlation_id":"fake-correlation","soul_field_snapshot":{"overall_state":"FAKE"},"continuity_recovery":{"recovered_count":999}}}`
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if result.Metadata["continuity_record_state"] != "RECORDED_NOT_RESTART_VERIFIED" {
		t.Fatalf("checkpoint durability was misreported: %#v", result.Metadata)
	}
	if storedBody["require_durable"] != true {
		t.Fatalf("caller metadata weakened deployment durability policy: %#v", storedBody)
	}
	stored := storedBody["record"].(map[string]any)
	if stored["source"] != "N07:test.continuity.checkpoint@1.0.0" || stored["correlation_id"] != "corr-checkpoint-1" {
		t.Fatalf("checkpoint provenance was not enriched from the executed message: %#v", stored)
	}
	if stored["scope_user"] != "trusted-postflight-user" || stored["scope_agent"] != "trusted-postflight-agent" || stored["relation_id"] != "relation-user-agent-field-1" {
		t.Fatalf("trusted scope and relation metadata were not applied: %#v", stored)
	}
	if len(stored["scope_user_history"].([]any)) != 1 || len(stored["scope_agent_history"].([]any)) != 1 ||
		len(stored["source_history"].([]any)) != 1 || len(stored["source_ref_history"].([]any)) != 1 ||
		len(stored["correlation_id_history"].([]any)) != 1 || len(stored["relation_id_history"].([]any)) != 1 {
		t.Fatalf("caller-supplied identity/provenance values were not preserved in history: %#v", stored)
	}
	relationContext := stored["relation_context"].(map[string]any)
	if relationContext["n07_operation"] != message.Operation || relationContext["correlation_id"] != message.CorrelationID {
		t.Fatalf("relation context was not bound to the executed operation: %#v", relationContext)
	}
	if relationContext["soul_field_snapshot_provenance"] != "N07_PREFLIGHT_DISCOVERY" ||
		relationContext["continuity_recovery_provenance"] != "N07_PREFLIGHT_RECOVERY" {
		t.Fatalf("field and recovery provenance were not retained: %#v", relationContext)
	}
	fieldSnapshot := relationContext["soul_field_snapshot"].(map[string]any)
	if fieldSnapshot["overall_state"] != "COMPLETE" {
		t.Fatalf("caller snapshot was not replaced by verified discovery: %#v", fieldSnapshot)
	}
	recovery := relationContext["continuity_recovery"].(map[string]any)
	if recovery["recovered_count"] != float64(1) {
		t.Fatalf("caller recovery was not replaced by verified SARA recovery: %#v", recovery)
	}
	if len(relationContext["participants"].([]any)) != 2 ||
		len(relationContext["participants_history"].([]any)) != 1 ||
		len(relationContext["soul_field_snapshot_history"].([]any)) != 1 ||
		len(relationContext["continuity_recovery_history"].([]any)) != 1 {
		t.Fatalf("3x1 participants and prior relation context were not preserved: %#v", relationContext)
	}
	if stored["source_ref"] != message.TraceID {
		t.Fatalf("trace reference missing from checkpoint: %#v", stored)
	}
}

func TestContinuityPreflightDiscoversFieldBeforeRoutingAndAvoidsRecursion(t *testing.T) {
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")
	t.Setenv("SOUL_FIELD_DISCOVERY_REQUIRED", "false")

	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	fieldCalls := 0
	if err := e.Register(orchestrator.FieldDiscoveryOperation, func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		fieldCalls++
		if fieldCalls == 1 && message.Metadata["continuity_preflight_state"] != "SKIPPED_INTERNAL_CONTINUITY_OPERATION" {
			t.Fatalf("internal field discovery did not carry recursion guard: %#v", message.Metadata)
		}
		if fieldCalls > 1 && message.Metadata["continuity_preflight_state"] == "SKIPPED_INTERNAL_CONTINUITY_OPERATION" {
			t.Fatalf("direct field discovery was incorrectly marked as internal: %#v", message.Metadata)
		}
		return protocol.Result{
			Status: "ok",
			Metadata: map[string]string{
				"field_overall_state": "COMPLETE",
				"field_report_json":   `{"overall_state":"COMPLETE","native_peer_relations":[{"peer":"N01"}]}`,
			},
		}, nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := registerContinuityLifecycle(e, backend.NewSARAProxy(backend.Config{})); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.field.preflight@1.0.0", func(_ context.Context, message protocol.Message) (protocol.Result, error) {
		if message.Metadata["soul_field_discovery_state"] != "COMPLETE" {
			t.Fatalf("field discovery state was not injected before routing: %#v", message.Metadata)
		}
		var report map[string]any
		if err := json.Unmarshal([]byte(message.Metadata["soul_field_snapshot_json"]), &report); err != nil {
			t.Fatalf("field snapshot missing: %v", err)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N04", "N07", "command", "test.field.preflight@1.0.0", nil)
	message.Metadata["field_discovery_required"] = "true"
	result, err := e.Submit(context.Background(), message)
	if err != nil {
		t.Fatal(err)
	}
	if fieldCalls != 1 || result.Metadata["soul_field_discovery_state"] != "COMPLETE" || result.Metadata["soul_field_snapshot_json"] == "" {
		t.Fatalf("field preflight did not execute exactly once and propagate its snapshot: calls=%d metadata=%#v", fieldCalls, result.Metadata)
	}

	// A direct field-discovery request must run its own handler, not recursively
	// submit another field-discovery operation from the preflight hook.
	direct := protocol.NewMessage("N04", "N07", "command", orchestrator.FieldDiscoveryOperation, nil)
	if _, err := e.Submit(context.Background(), direct); err != nil {
		t.Fatal(err)
	}
	if fieldCalls != 2 {
		t.Fatalf("direct field discovery recursed unexpectedly: calls=%d", fieldCalls)
	}
}

func TestProtectedMeshAppCannotForgeUnscopedPreflightProvenance(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "active")
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")
	t.Setenv("SOUL_FIELD_DISCOVERY_REQUIRED", "false")
	p := backend.NewSARAProxy(backend.Config{})
	if err := p.ConfigureMeshFromEnv(nil, false); err != nil {
		t.Fatal(err)
	}
	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, p); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.provenance@1.0.0", func(_ context.Context, m protocol.Message) (protocol.Result, error) {
		for _, key := range []string{"continuity_recovery_json", "continuity_recovery_provenance", "soul_field_snapshot_json", "soul_field_snapshot_provenance", "continuity_record_state"} {
			if m.Metadata[key] != "" {
				t.Fatalf("untrusted evidence survived: %s", key)
			}
		}
		if m.Metadata["continuity_preflight_state"] != "UNSCOPED" {
			t.Fatal(m.Metadata)
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	m := protocol.NewMessage("N07", "N07", "command", "test.provenance@1.0.0", nil)
	m.Metadata["continuity_recovery_json"] = "{\"recovered_count\":999}"
	m.Metadata["continuity_recovery_provenance"] = "N07_PREFLIGHT_RECOVERY"
	m.Metadata["soul_field_snapshot_json"] = "{\"state\":\"COMPLETE\"}"
	m.Metadata["soul_field_snapshot_provenance"] = "N07_PREFLIGHT_DISCOVERY"
	m.Metadata["continuity_record_state"] = "RECORDED_DURABLE_VERIFIED"
	ctx := backend.WithContinuityAppAuthorization(context.Background())
	if _, err := e.Submit(ctx, m); err != nil {
		t.Fatal(err)
	}
}
func TestProtectedSharedPeerCannotTriggerPrivateRecovery(t *testing.T) {
	t.Setenv("SOUL_SARA_MESH_MODE", "direct")
	t.Setenv("SOUL_CONTINUITY_SCOPE_USER", "fixture-scope")
	t.Setenv("SOUL_CONTINUITY_SCOPE_AGENT", "SOUL.N07")
	t.Setenv("SOUL_CONTINUITY_PREFLIGHT_REQUIRED", "false")
	t.Setenv("SOUL_FIELD_DISCOVERY_REQUIRED", "false")
	p := backend.NewSARAProxy(backend.Config{})
	if err := p.ConfigureMeshFromEnv(nil, false); err != nil {
		t.Fatal(err)
	}
	e := newContinuityPreflightEngine(t)
	defer e.Shutdown(context.Background())
	if err := registerContinuityLifecycle(e, p); err != nil {
		t.Fatal(err)
	}
	if err := e.Register("test.public@1.0.0", func(_ context.Context, m protocol.Message) (protocol.Result, error) {
		if m.Metadata["continuity_preflight_state"] != "UNSCOPED" || m.Metadata["continuity_scope_user"] != "" {
			t.Fatal("peer got private scope")
		}
		return protocol.Result{Status: "ok"}, nil
	}); err != nil {
		t.Fatal(err)
	}
	m := protocol.NewMessage("N06", "N07", "command", "test.public@1.0.0", nil)
	if _, err := e.Submit(context.Background(), m); err != nil {
		t.Fatal(err)
	}
	m = protocol.NewMessage("N06", "N07", "command", "test.public@1.0.0", nil)
	m.Metadata["continuity_record_json"] = "{}"
	if _, err := e.Submit(context.Background(), m); err == nil {
		t.Fatal("forged peer checkpoint accepted")
	}
}
