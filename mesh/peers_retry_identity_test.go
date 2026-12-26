package mesh

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

type retryIdentityEnvelope struct {
	ID            string `json:"id"`
	CorrelationID string `json:"correlationId"`
	Nonce         string `json:"nonce"`
}

func TestPeerClientRetriesReuseLogicalMessageIdentity(t *testing.T) {
	var mu sync.Mutex
	var attempts []retryIdentityEnvelope

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		var envelope retryIdentityEnvelope
		if err := json.NewDecoder(r.Body).Decode(&envelope); err != nil {
			t.Errorf("decode retry envelope: %v", err)
			http.Error(w, "invalid envelope", http.StatusBadRequest)
			return
		}
		mu.Lock()
		attempts = append(attempts, envelope)
		mu.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusServiceUnavailable)
		_, _ = w.Write([]byte(`{"error":"retryable"}`))
	}))
	defer server.Close()

	client := &PeerClient{
		peers: map[string]PeerInfo{
			"N01": {Nucleus: "N01", URL: server.URL, Circuit: CircuitClosed},
		},
		client:   server.Client(),
		secret:   "0123456789abcdef0123456789abcdef",
		maxRetry: 2,
		cooldown: time.Second,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, err := client.CallWithCorrelation(ctx, "N01", "mesh.ping", map[string]any{"probe": true}, "corr-stable-retry-test")
	if err == nil {
		t.Fatal("expected retryable server failures to be returned after the retry budget")
	}

	mu.Lock()
	defer mu.Unlock()
	if len(attempts) != 2 {
		t.Fatalf("expected exactly two transport attempts, got %d", len(attempts))
	}
	if attempts[0].ID == "" || attempts[0].ID != attempts[1].ID {
		t.Fatalf("logical message ID changed across retries: first=%q second=%q", attempts[0].ID, attempts[1].ID)
	}
	if attempts[0].CorrelationID != "corr-stable-retry-test" || attempts[1].CorrelationID != attempts[0].CorrelationID {
		t.Fatalf("correlation ID changed across retries: first=%q second=%q", attempts[0].CorrelationID, attempts[1].CorrelationID)
	}
	if attempts[0].Nonce == "" || attempts[1].Nonce == "" || attempts[0].Nonce == attempts[1].Nonce {
		t.Fatalf("each signed transport attempt must use a fresh nonce: first=%q second=%q", attempts[0].Nonce, attempts[1].Nonce)
	}
}
