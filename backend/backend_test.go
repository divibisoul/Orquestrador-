package backend

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/divibisoul/Orquestrador-/protocol"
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


func TestSupabaseRecordRunVerifiedReadsBackExactReceipt(t *testing.T) {
	var stored map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/n07_runs":
			if err := json.NewDecoder(r.Body).Decode(&stored); err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/n07_runs":
			if r.URL.Query().Get("trace_id") != "eq.trace-verified" {
				t.Fatalf("unexpected trace filter: %q", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `[{"id":"run-receipt-1","trace_id":"trace-verified","correlation_id":"corr-verified","status":"blocked","created_at":"2026-12-26T02:00:00Z"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store := NewSupabaseStore(Config{SupabaseURL: server.URL, SupabaseServiceKey: "service-key"})
	receipt, err := store.RecordRunVerified(context.Background(), map[string]any{
		"trace_id": "trace-verified", "correlation_id": "corr-verified",
		"source": "N07.rgo.trinity", "operation": "rgo.trinity.process@1.0.0",
		"status": "blocked", "error": "N01 HortaCore is process-local",
		"metadata": map[string]any{
			"request": map[string]any{"correlation_id": "corr-verified"},
			"result":  map[string]any{"hortacore_durable": "false", "stage_failure": "preserved"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.ID != "run-receipt-1" || receipt.TraceID != "trace-verified" || receipt.CorrelationID != "corr-verified" || receipt.Status != "blocked" {
		t.Fatalf("unexpected verified receipt: %#v", receipt)
	}
	if receipt.CreatedAt.IsZero() {
		t.Fatalf("read-back timestamp missing: %#v", receipt)
	}
	meta, ok := stored["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("result metadata not stored: %#v", stored)
	}
	resultMeta, ok := meta["result"].(map[string]any)
	if !ok || resultMeta["hortacore_durable"] != "false" {
		t.Fatalf("RGO metadata missing from durable run row: %#v", stored)
	}
}

func TestSupabaseRecordArtifactVerifiedReadsBackCID(t *testing.T) {
	var stored map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/rest/v1/n07_artifacts":
			if err := json.NewDecoder(r.Body).Decode(&stored); err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(http.StatusCreated)
		case r.Method == http.MethodGet && r.URL.Path == "/rest/v1/n07_artifacts":
			if r.URL.Query().Get("cid") != "eq."+testCID {
				t.Fatalf("unexpected CID filter: %q", r.URL.RawQuery)
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `[{"id":"artifact-receipt-1","cid":"`+testCID+`","filename":"trace.json","size_bytes":42,"created_at":"2026-12-26T02:00:00Z"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	store := NewSupabaseStore(Config{SupabaseURL: server.URL, SupabaseServiceKey: "service-key"})
	receipt, err := store.RecordArtifactVerified(context.Background(), map[string]any{
		"cid": testCID, "filename": "trace.json", "size_bytes": 42,
		"metadata": map[string]any{"artifact_type": "rgo_execution_evidence"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if receipt.ID != "artifact-receipt-1" || receipt.CID != testCID || receipt.SizeBytes != 42 {
		t.Fatalf("unexpected verified artifact receipt: %#v", receipt)
	}
	if stored["cid"] != testCID {
		t.Fatalf("artifact row not recorded: %#v", stored)
	}
}

func TestPersistRunResultPreservesResultMetadataAndFailure(t *testing.T) {
	var stored map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			if err := json.NewDecoder(r.Body).Decode(&stored); err != nil {
				t.Fatal(err)
			}
			w.WriteHeader(http.StatusCreated)
		case http.MethodGet:
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `[{"id":"persisted-run-1","trace_id":"trace-rgo-1","correlation_id":"corr-rgo-1","status":"blocked","created_at":"2026-12-26T02:00:00Z"}]`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	s := New(nil, Config{SupabaseURL: server.URL, SupabaseServiceKey: "service-key"})
	result := protocol.Result{
		TraceID: "trace-rgo-1", CorrelationID: "corr-rgo-1",
		Source: "N07.rgo.trinity", Target: "N01", Status: "blocked",
		Error: "N01 HortaCore has no durable receipt",
		Metadata: map[string]string{
			"hortacore_durable": "false",
			"hortacore_storage_scope": "PROCESS_LOCAL",
			"failed_stage_output_hash": "sha256:failed-output",
		},
	}
	meta := s.persistRunResult(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, map[string]string{
		"correlation_id": "corr-rgo-1",
	}, result)
	if meta["persistence_state"] != "VERIFIED" || meta["persistence_receipt_id"] != "persisted-run-1" {
		t.Fatalf("durable run receipt not exposed: %#v", meta)
	}
	if stored["error"] != "N01 HortaCore has no durable receipt" {
		t.Fatalf("execution failure not persisted: %#v", stored)
	}
	metadata, _ := stored["metadata"].(map[string]any)
	resultMetadata, _ := metadata["result"].(map[string]any)
	if resultMetadata["hortacore_storage_scope"] != "PROCESS_LOCAL" || resultMetadata["failed_stage_output_hash"] != "sha256:failed-output" {
		t.Fatalf("RGO failure evidence not persisted: %#v", stored)
	}
}

func TestPersistRunResultBlocksWhenSupabaseIsInactiveOrUnconfigured(t *testing.T) {
	s := New(nil, Config{})
	meta := s.persistRunResult(context.Background(), "rgo.trinity.process@1.0.0", []float64{0}, nil, protocol.Result{
		TraceID: "trace-unconfigured", CorrelationID: "corr-unconfigured",
		Source: "N07", Target: "N01", Status: "blocked",
		Metadata: map[string]string{"hortacore_durable": "false"},
	})
	if meta["persistence_state"] != "BLOCKED" || !strings.Contains(meta["persistence_error"], "not configured") {
		t.Fatalf("unconfigured store must fail closed: %#v", meta)
	}
}

func TestServerExposesArtifactPersistenceFailure(t *testing.T) {
	storageServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, "{\"cid\":\""+testCID+"\"}")
	}))
	defer storageServer.Close()

	supabaseServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "persistence unavailable")
	}))
	defer supabaseServer.Close()

	server := New(nil, Config{
		AppToken: "app-token", Web3StorageURL: storageServer.URL, Web3StorageToken: "storage-token",
		IPFSGatewayURL: storageServer.URL + "/ipfs", SupabaseURL: supabaseServer.URL,
		SupabaseServiceKey: "service-key",
	})
	req := httptest.NewRequest(http.MethodPost, "/v1/storage/upload", strings.NewReader("hello"))
	req.Header.Set("Authorization", "Bearer app-token")
	req.Header.Set("X-Filename", "artifact.txt")
	rec := httptest.NewRecorder()
	server.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("upload itself should remain successful: status=%d body=%s", rec.Code, rec.Body.String())
	}
	var response map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &response); err != nil {
		t.Fatal(err)
	}
	persistence, ok := response["persistence"].(map[string]any)
	persistenceError, _ := persistence["error"].(string)
	if !ok || persistence["state"] != "BLOCKED" || !strings.Contains(persistenceError, "persistence unavailable") {
		t.Fatalf("artifact persistence failure was hidden: %#v", response)
	}
}

func TestServerRejectsNonGETStorageReads(t *testing.T) {
	server := New(nil, Config{AppToken: "app-token"})
	for _, path := range []string{"/v1/storage/status/" + testCID, "/v1/storage/object/" + testCID} {
		req := httptest.NewRequest(http.MethodPost, path, nil)
		req.Header.Set("Authorization", "Bearer app-token")
		rec := httptest.NewRecorder()
		server.Handler().ServeHTTP(rec, req)
		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405 for %s, got %d", path, rec.Code)
		}
	}
}
