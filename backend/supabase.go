package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type SupabaseStore struct {
	baseURL       string
	serviceKey    string
	runsTable     string
	artifactTable string
	client        *http.Client
}

func NewSupabaseStore(cfg Config) *SupabaseStore {
	runsTable := strings.TrimSpace(cfg.SupabaseRunsTable)
	if runsTable == "" {
		runsTable = "n07_runs"
	}
	artifactTable := strings.TrimSpace(cfg.SupabaseArtifactsTable)
	if artifactTable == "" {
		artifactTable = "n07_artifacts"
	}
	return &SupabaseStore{
		baseURL:       strings.TrimRight(cfg.SupabaseURL, "/"),
		serviceKey:    cfg.SupabaseServiceKey,
		runsTable:     runsTable,
		artifactTable: artifactTable,
		client:        &http.Client{},
	}
}

func (s *SupabaseStore) Configured() bool {
	return strings.TrimSpace(s.baseURL) != "" && strings.TrimSpace(s.serviceKey) != ""
}

func (s *SupabaseStore) insert(ctx context.Context, table string, row map[string]any) error {
	if !s.Configured() {
		return errors.New("Supabase server credentials are not configured")
	}
	body, err := json.Marshal(row)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.baseURL+"/rest/v1/"+url.PathEscape(table), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("apikey", s.serviceKey)
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Prefer", "return=minimal")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return fmt.Errorf("Supabase insert failed: %s", strings.TrimSpace(string(data)))
	}
	return nil
}

func (s *SupabaseStore) RecordRun(ctx context.Context, row map[string]any) error {
	if row == nil {
		return errors.New("run row is required")
	}
	return s.insert(ctx, s.runsTable, row)
}

func (s *SupabaseStore) RecordArtifact(ctx context.Context, row map[string]any) error {
	if row == nil {
		return errors.New("artifact row is required")
	}
	return s.insert(ctx, s.artifactTable, row)
}


type RunReceipt struct {
	ID            string    `json:"id"`
	TraceID       string    `json:"trace_id"`
	CorrelationID string    `json:"correlation_id"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
}

type ArtifactReceipt struct {
	ID        string    `json:"id"`
	CID       string    `json:"cid"`
	Filename  string    `json:"filename"`
	SizeBytes int64     `json:"size_bytes"`
	CreatedAt time.Time `json:"created_at"`
}

// VerifyRun performs a read-after-write lookup through the existing n07_runs
// authority. A successful insert alone is not promoted to a verified receipt.
func (s *SupabaseStore) VerifyRun(ctx context.Context, traceID, correlationID string) (RunReceipt, error) {
	if !s.Configured() {
		return RunReceipt{}, errors.New("Supabase server credentials are not configured")
	}
	traceID = strings.TrimSpace(traceID)
	correlationID = strings.TrimSpace(correlationID)
	if traceID == "" || correlationID == "" {
		return RunReceipt{}, errors.New("trace_id and correlation_id are required for run verification")
	}
	query := "select=id,trace_id,correlation_id,status,created_at&trace_id=eq." + url.QueryEscape(traceID) + "&limit=2"
	endpoint := s.baseURL + "/rest/v1/" + url.PathEscape(s.runsTable) + "?" + query
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return RunReceipt{}, err
	}
	req.Header.Set("apikey", s.serviceKey)
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return RunReceipt{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return RunReceipt{}, fmt.Errorf("Supabase run verification failed: %s", strings.TrimSpace(string(data)))
	}
	var rows []RunReceipt
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows); err != nil {
		return RunReceipt{}, fmt.Errorf("Supabase run verification decode failed: %w", err)
	}
	if len(rows) != 1 {
		return RunReceipt{}, fmt.Errorf("Supabase run verification expected exactly one row, got %d", len(rows))
	}
	if rows[0].TraceID != traceID || rows[0].CorrelationID != correlationID {
		return RunReceipt{}, errors.New("Supabase run verification identity mismatch")
	}
	return rows[0], nil
}

func (s *SupabaseStore) RecordRunVerified(ctx context.Context, row map[string]any) (RunReceipt, error) {
	if row == nil {
		return RunReceipt{}, errors.New("run row is required")
	}
	traceID, _ := row["trace_id"].(string)
	correlationID, _ := row["correlation_id"].(string)
	if strings.TrimSpace(traceID) == "" || strings.TrimSpace(correlationID) == "" {
		return RunReceipt{}, errors.New("run trace_id and correlation_id are required")
	}
	if err := s.RecordRun(ctx, row); err != nil {
		return RunReceipt{}, err
	}
	return s.VerifyRun(ctx, traceID, correlationID)
}

// VerifyArtifact performs a read-after-write lookup through the existing
// n07_artifacts authority using the content identifier as its stable key.
func (s *SupabaseStore) VerifyArtifact(ctx context.Context, cid string) (ArtifactReceipt, error) {
	if !s.Configured() {
		return ArtifactReceipt{}, errors.New("Supabase server credentials are not configured")
	}
	cid = strings.TrimSpace(cid)
	if cid == "" {
		return ArtifactReceipt{}, errors.New("artifact cid is required for verification")
	}
	query := "select=id,cid,filename,size_bytes,created_at&cid=eq." + url.QueryEscape(cid) + "&limit=2"
	endpoint := s.baseURL + "/rest/v1/" + url.PathEscape(s.artifactTable) + "?" + query
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return ArtifactReceipt{}, err
	}
	req.Header.Set("apikey", s.serviceKey)
	req.Header.Set("Authorization", "Bearer "+s.serviceKey)
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return ArtifactReceipt{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		return ArtifactReceipt{}, fmt.Errorf("Supabase artifact verification failed: %s", strings.TrimSpace(string(data)))
	}
	var rows []ArtifactReceipt
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows); err != nil {
		return ArtifactReceipt{}, fmt.Errorf("Supabase artifact verification decode failed: %w", err)
	}
	if len(rows) != 1 || rows[0].CID != cid {
		return ArtifactReceipt{}, fmt.Errorf("Supabase artifact verification expected one matching row, got %d", len(rows))
	}
	return rows[0], nil
}

func (s *SupabaseStore) RecordArtifactVerified(ctx context.Context, row map[string]any) (ArtifactReceipt, error) {
	if row == nil {
		return ArtifactReceipt{}, errors.New("artifact row is required")
	}
	cid, _ := row["cid"].(string)
	if strings.TrimSpace(cid) == "" {
		return ArtifactReceipt{}, errors.New("artifact cid is required")
	}
	if err := s.RecordArtifact(ctx, row); err != nil {
		return ArtifactReceipt{}, err
	}
	return s.VerifyArtifact(ctx, cid)
}
