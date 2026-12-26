package backend

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const testCID = "bafybeibhybbpoqakv7pfj5nlrpmldkgiuksmbi3t2cnhxqxnqvbzkhyzjy"

func TestWeb3StorageUploadAndStatus(t *testing.T) {
	var gotAuth string
	var gotName string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotName = r.Header.Get("X-Name")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/upload":
			body, _ := io.ReadAll(r.Body)
			if string(body) != "hello" {
				t.Fatalf("unexpected upload body: %q", string(body))
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"cid":"`+testCID+`"}`)
		case r.Method == http.MethodGet && r.URL.Path == "/status/"+testCID:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"cid":"`+testCID+`","status":"pinned"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	s := NewWeb3Storage(Config{
		Web3StorageURL:   server.URL,
		Web3StorageToken: "secret",
		IPFSGatewayURL:   server.URL + "/ipfs",
	})
	cid, size, err := s.Upload(context.Background(), strings.NewReader("hello"), "artifact.bin")
	if err != nil || cid != testCID || size != 5 {
		t.Fatalf("unexpected upload result cid=%q size=%d err=%v", cid, size, err)
	}
	if gotAuth != "Bearer secret" || gotName != "artifact.bin" {
		t.Fatalf("unexpected upload headers auth=%q name=%q", gotAuth, gotName)
	}
	status, err := s.Status(context.Background(), cid)
	if err != nil || status["status"] != "pinned" {
		t.Fatalf("unexpected status: %#v err=%v", status, err)
	}
	if got := s.ObjectURL(cid); got != server.URL+"/ipfs/"+testCID {
		t.Fatalf("unexpected object URL: %q", got)
	}
}

func TestWeb3StorageRejectsEmptyAndUnavailable(t *testing.T) {
	s := NewWeb3Storage(Config{})
	if _, _, err := s.Upload(context.Background(), strings.NewReader("x"), "x"); err == nil {
		t.Fatal("expected unconfigured storage to fail")
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = io.WriteString(w, "bad upload")
	}))
	defer server.Close()
	s = NewWeb3Storage(Config{Web3StorageURL: server.URL, Web3StorageToken: "secret"})
	if _, _, err := s.Upload(context.Background(), nil, "x"); err == nil {
		t.Fatal("expected nil body to fail")
	}
	if _, _, err := s.Upload(context.Background(), strings.NewReader("x"), "x"); err == nil {
		t.Fatal("expected remote upload error")
	}
}

func TestWeb3StorageHonorsCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()
	s := NewWeb3Storage(Config{Web3StorageURL: server.URL, Web3StorageToken: "secret"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, err := s.Upload(ctx, strings.NewReader("x"), "x")
	if err == nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation, got %v", err)
	}
}

func TestSupabaseRecordRun(t *testing.T) {
	var gotAPIKey, gotAuthorization, gotPrefer string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAPIKey = r.Header.Get("apikey")
		gotAuthorization = r.Header.Get("Authorization")
		gotPrefer = r.Header.Get("Prefer")
		if r.Method != http.MethodPost || r.URL.Path != "/rest/v1/n07_runs" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()

	s := NewSupabaseStore(Config{SupabaseURL: server.URL, SupabaseServiceKey: "service-key", SupabaseRunsTable: "n07_runs"})
	if err := s.RecordRun(context.Background(), map[string]any{"trace_id": "t1", "status": "ok"}); err != nil {
		t.Fatal(err)
	}
	if gotAPIKey != "service-key" || gotAuthorization != "Bearer service-key" || gotPrefer != "return=minimal" {
		t.Fatalf("unexpected Supabase headers: apikey=%q auth=%q prefer=%q", gotAPIKey, gotAuthorization, gotPrefer)
	}
}

func TestSupabaseValidation(t *testing.T) {
	s := NewSupabaseStore(Config{})
	if err := s.RecordRun(context.Background(), nil); err == nil {
		t.Fatal("expected nil run row to fail")
	}
	if err := s.RecordArtifact(context.Background(), map[string]any{"x": 1}); err == nil {
		t.Fatal("expected unconfigured store to fail")
	}
}

func TestMapIntentExposesSARAContinuityAndFederatedContext(t *testing.T) {
	values, metadata, err := mapIntent("sara.continuity.record", map[string]any{
		"record": map[string]any{
			"record_id":   "task-1",
			"scope_user":  "user-scope",
			"scope_agent": "SOUL.N07",
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 1 || metadata["sara_require_durable"] != "true" || !strings.Contains(metadata["sara_record_json"], `"record_id":"task-1"`) {
		t.Fatalf("continuity record intent was not mapped safely: values=%v metadata=%#v", values, metadata)
	}
	if strings.Contains(metadata["sara_record_json"], `"scope_user"`) || strings.Contains(metadata["sara_record_json"], `"scope_agent"`) {
		t.Fatalf("request-supplied tenant scope must be stripped before routing: %s", metadata["sara_record_json"])
	}

	_, recoverMetadata, err := mapIntent("sara.continuity.recover", map[string]any{
		"scope_user":     "user-scope",
		"scope_agent":    "SOUL.N07",
		"include_closed": false,
		"limit":          float64(12),
		"offset":         float64(24),
		"snapshot_at":    "2026-12-26T01:00:00Z",
		"query":          "field",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, exists := recoverMetadata["sara_scope_user"]; exists {
		t.Fatalf("request-supplied continuity scope must not be trusted: %#v", recoverMetadata)
	}
	if _, exists := recoverMetadata["sara_scope_agent"]; exists {
		t.Fatalf("request-supplied continuity agent must not be trusted: %#v", recoverMetadata)
	}
	if recoverMetadata["sara_limit"] != "12" || recoverMetadata["sara_offset"] != "24" || recoverMetadata["sara_snapshot_at"] != "2026-12-26T01:00:00Z" || recoverMetadata["sara_query"] != "field" {
		t.Fatalf("continuity recovery pagination or query was lost: %#v", recoverMetadata)
	}
	if operationForTool("sara.continuity.recover") != "sara.continuity.recover@1.0.0" {
		t.Fatal("continuity tool did not resolve to its versioned operation")
	}
	_, fieldMetadata, err := mapIntent("soul.field.discover", map[string]any{
		"include_state":                     true,
		"continuity_scope_user":             "user-scope",
		"continuity_scope_agent":            "SOUL.N07",
		"continuity_relation_id":            "relation-user-agent-field-1",
		"continuity_preflight_required":     true,
		"field_discovery_required":          true,
		"continuity_record":                 map[string]any{"record_id": "field-task-1", "last_confirmed_state": map[string]any{"stage": "discovery"}},
		"continuity_record_require_durable": true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if operationForTool("soul.field.discover") != "soul.field.discover@1.0.0" || fieldMetadata["include_state"] != "true" || fieldMetadata["continuity_relation_id"] != "relation-user-agent-field-1" || fieldMetadata["continuity_preflight_required"] != "true" || fieldMetadata["field_discovery_required"] != "true" || !strings.Contains(fieldMetadata["continuity_record_json"], "field-task-1") || fieldMetadata["continuity_record_require_durable"] != "true" {
		t.Fatalf("field discovery intent did not preserve relation and checkpoint: %#v", fieldMetadata)
	}

	_, cycleMetadata, err := mapIntent("sara.cycle", map[string]any{
		"input":   "integrate field",
		"context": map[string]any{"field_snapshot": map[string]any{"peers": []any{"N01", "N02"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cycleMetadata["sara_context_json"], "field_snapshot") {
		t.Fatalf("federated context was not mapped into SARA cycle: %#v", cycleMetadata)
	}
}
