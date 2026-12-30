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

	"strconv"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

// SARAProxy is the N07 -> SARA service boundary.
// It does not reproduce SARA internals; it transports requests/results.
type SARAProxy struct {
	BaseURL     string
	Token       string
	Client      *http.Client
	Timeout     time.Duration
	MeshRouting *SaraMeshRouting
	// Optional receipt observer; installed before serving; never controls SARA.
	VagusReceiptObserver func(context.Context, VagusReceipt) error
}

func NewSARAProxy(cfg Config) *SARAProxy {
	timeout := cfg.SARARequestTimeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &SARAProxy{
		BaseURL: strings.TrimRight(strings.TrimSpace(cfg.SARAServiceURL), "/"),
		Token:   cfg.SARAServiceToken,
		Client:  &http.Client{Timeout: timeout},
		Timeout: timeout,
	}
}

func (p *SARAProxy) Configured() bool {
	if p == nil {
		return false
	}
	if p.MeshRouting != nil {
		if p.MeshRouting.Mode == "active" {
			return p.MeshRouting.ready && p.MeshRouting.call != nil
		}
		if p.MeshRouting.Mode == "canary" {
			return p.MeshRouting.ready && p.MeshRouting.call != nil && p.BaseURL != "" && p.Token != ""
		}
	}
	return p.BaseURL != "" && p.Token != ""
}

func (p *SARAProxy) directRequest(ctx context.Context, method, path string, body any, correlationID string, out *map[string]any) error {
	if p == nil || p.BaseURL == "" || p.Token == "" {
		return errors.New("SARA service is not configured")
	}
	if ctx == nil {
		return errors.New("context is nil")
	}
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode SARA request: %w", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, p.BaseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+p.Token)
	if correlationID = strings.TrimSpace(correlationID); correlationID != "" {
		req.Header.Set("X-Correlation-ID", correlationID)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := p.Client.Do(req)
	if err != nil {
		return fmt.Errorf("SARA transport: %w", err)
	}
	defer resp.Body.Close()

	if resp.ContentLength > 2<<20 {
		return errors.New("SARA response exceeds 2 MiB")
	}
	limited := io.LimitReader(resp.Body, 2<<20)
	var payload map[string]any
	if err := json.NewDecoder(limited).Decode(&payload); err != nil {
		return fmt.Errorf("decode SARA response: %w", err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if errValue, ok := payload["error"]; ok {
			return fmt.Errorf("SARA HTTP %d: %v", resp.StatusCode, errValue)
		}
		return fmt.Errorf("SARA HTTP %d", resp.StatusCode)
	}
	if out != nil {
		*out = payload
	}
	return nil
}

func (p *SARAProxy) Cycle(ctx context.Context, input, cycleID, correlationID string) (map[string]any, error) {
	body := map[string]any{"input": input}
	if strings.TrimSpace(cycleID) != "" {
		body["cycle_id"] = strings.TrimSpace(cycleID)
	}
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/cycle", body, correlationID, &out)
	return out, err
}

func (p *SARAProxy) CycleWithContext(ctx context.Context, input, cycleID, correlationID string, contextPayload map[string]any) (map[string]any, error) {
	body := map[string]any{"input": input}
	if strings.TrimSpace(cycleID) != "" {
		body["cycle_id"] = strings.TrimSpace(cycleID)
	}
	if contextPayload != nil {
		body["context"] = contextPayload
	}
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/cycle", body, correlationID, &out)
	return out, err
}

func (p *SARAProxy) Audit(ctx context.Context, input, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/audit", map[string]any{"input": input}, correlationID, &out)
	return out, err
}

func (p *SARAProxy) Regenerate(ctx context.Context, input, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/regenerate", map[string]any{"input": input}, correlationID, &out)
	return out, err
}

func (p *SARAProxy) State(ctx context.Context, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodGet, "/v1/state", nil, correlationID, &out)
	return out, err
}

func (p *SARAProxy) Capabilities(ctx context.Context, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodGet, "/v1/capabilities", nil, correlationID, &out)
	return out, err
}

func (p *SARAProxy) ContinuityRecord(ctx context.Context, record map[string]any, requireDurable bool, correlationID string) (map[string]any, error) {
	if record == nil {
		return nil, errors.New("continuity record is required")
	}
	var out map[string]any
	body := map[string]any{"record": record, "require_durable": requireDurable}
	if err := p.request(ctx, http.MethodPost, "/v1/continuity/record", body, correlationID, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *SARAProxy) ContinuityRecover(ctx context.Context, scopeUser, scopeAgent string, includeClosed bool, query string, limit int, correlationID string) (map[string]any, error) {
	return p.ContinuityRecoverPage(ctx, scopeUser, scopeAgent, includeClosed, query, limit, 0, "", correlationID)
}

func (p *SARAProxy) ContinuityRecoverPage(ctx context.Context, scopeUser, scopeAgent string, includeClosed bool, query string, limit, offset int, snapshotAt, correlationID string) (map[string]any, error) {
	scopeUser = strings.TrimSpace(scopeUser)
	scopeAgent = strings.TrimSpace(scopeAgent)
	if scopeUser == "" || scopeAgent == "" {
		return nil, errors.New("continuity scope_user and scope_agent are required")
	}
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 100 {
		return nil, errors.New("continuity limit must be between 1 and 100")
	}
	if offset < 0 {
		return nil, errors.New("continuity offset must be non-negative")
	}
	var out map[string]any
	body := map[string]any{
		"scope_user": scopeUser, "scope_agent": scopeAgent,
		"include_closed": includeClosed, "query": query, "limit": limit, "offset": offset,
	}
	if strings.TrimSpace(snapshotAt) != "" {
		body["snapshot_at"] = snapshotAt
	}
	if err := p.request(ctx, http.MethodPost, "/v1/continuity/recover", body, correlationID, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *SARAProxy) ContinuityStatus(ctx context.Context, correlationID string) (map[string]any, error) {
	var out map[string]any
	if err := p.request(ctx, http.MethodGet, "/v1/continuity/status", nil, correlationID, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (p *SARAProxy) PublishVagus(ctx context.Context, event map[string]any, correlationID string) (map[string]any, error) {
	var out map[string]any
	if event == nil {
		return nil, errors.New("Vagus event is required")
	}
	if err := p.request(ctx, http.MethodPost, "/v1/vagus", event, correlationID, &out); err != nil {
		return nil, err
	}
	if p.VagusReceiptObserver != nil {
		out["vagus_receipt_transport"] = p.observeVagusReceipt(ctx, event, out, correlationID)
	}
	return out, nil
}

func (p *SARAProxy) Trace(ctx context.Context, cycleID, correlationID string) (map[string]any, error) {
	cycleID = strings.TrimSpace(cycleID)
	if cycleID == "" {
		return nil, errors.New("cycle id is required")
	}
	var out map[string]any
	err := p.request(ctx, http.MethodGet, "/v1/trace/"+url.PathEscape(cycleID), nil, correlationID, &out)
	return out, err
}

func RegisterSARAOperations(e *orchestrator.Engine, proxy *SARAProxy) error {
	if e == nil {
		return errors.New("orchestrator engine is required")
	}
	if proxy == nil {
		return errors.New("SARA proxy is required")
	}

	registrations := []struct {
		name string
		call func(context.Context, protocol.Message) (protocol.Result, error)
	}{
		{"sara.cycle@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			input := strings.TrimSpace(message.Metadata["sara_input"])
			cycleID := strings.TrimSpace(message.Metadata["sara_cycle_id"])
			if input == "" {
				return protocol.Result{}, errors.New("metadata.sara_input is required")
			}
			var out map[string]any
			var err error
			federatedContext := make(map[string]any)
			if rawContext := strings.TrimSpace(message.Metadata["sara_context_json"]); rawContext != "" {
				if err := json.Unmarshal([]byte(rawContext), &federatedContext); err != nil {
					return protocol.Result{}, fmt.Errorf("metadata.sara_context_json: %w", err)
				}
				federatedContext["request_context_provenance"] = "CALLER_SUPPLIED_UNVERIFIED"
				for _, key := range []string{"continuity_recovery_provenance", "soul_field_snapshot_provenance"} {
					if _, exists := federatedContext[key]; exists {
						federatedContext[key] = "CALLER_SUPPLIED_UNVERIFIED"
					}
				}
			}
			if rawRecovery := strings.TrimSpace(message.Metadata["continuity_recovery_json"]); rawRecovery != "" &&
				message.Metadata["continuity_recovery_provenance"] == "N07_PREFLIGHT_RECOVERY" {
				var recovery map[string]any
				if err := json.Unmarshal([]byte(rawRecovery), &recovery); err != nil {
					return protocol.Result{}, fmt.Errorf("metadata.continuity_recovery_json: %w", err)
				}
				replaceContextValueWithHistory(federatedContext, "continuity_recovery", recovery)
				federatedContext["continuity_recovery_provenance"] = "N07_PREFLIGHT_RECOVERY"
			} else if _, exists := federatedContext["continuity_recovery"]; exists {
				federatedContext["continuity_recovery_provenance"] = "CALLER_SUPPLIED_UNVERIFIED"
			}
			if rawField := strings.TrimSpace(message.Metadata["soul_field_snapshot_json"]); rawField != "" &&
				message.Metadata["soul_field_snapshot_provenance"] == "N07_PREFLIGHT_DISCOVERY" {
				var fieldSnapshot map[string]any
				if err := json.Unmarshal([]byte(rawField), &fieldSnapshot); err != nil {
					return protocol.Result{}, fmt.Errorf("metadata.soul_field_snapshot_json: %w", err)
				}
				replaceContextValueWithHistory(federatedContext, "soul_field_snapshot", fieldSnapshot)
				federatedContext["soul_field_snapshot_provenance"] = "N07_PREFLIGHT_DISCOVERY"
			} else if _, exists := federatedContext["soul_field_snapshot"]; exists {
				federatedContext["soul_field_snapshot_provenance"] = "CALLER_SUPPLIED_UNVERIFIED"
			}
			if len(federatedContext) > 0 {
				out, err = proxy.CycleWithContext(ctx, input, cycleID, message.CorrelationID, federatedContext)
			} else {
				out, err = proxy.Cycle(ctx, input, cycleID, message.CorrelationID)
			}
			return proxy.saraResult(message, out, err)
		}},
		{"sara.audit@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			input := strings.TrimSpace(message.Metadata["sara_input"])
			if input == "" {
				return protocol.Result{}, errors.New("metadata.sara_input is required")
			}
			out, err := proxy.Audit(ctx, input, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.regenerate@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			input := strings.TrimSpace(message.Metadata["sara_input"])
			if input == "" {
				return protocol.Result{}, errors.New("metadata.sara_input is required")
			}
			out, err := proxy.Regenerate(ctx, input, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.state@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.State(ctx, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.capabilities@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.Capabilities(ctx, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.ccro.describe@1.0.0", proxy.ccroMeshOperation},
		{"sara.ccro.validate@1.0.0", proxy.ccroMeshOperation},
		{"sara.ccro.transition@1.0.0", proxy.ccroMeshOperation},
		{"sara.ccro.reopen@1.0.0", proxy.ccroMeshOperation},
		{"sara.trace@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			cycleID := strings.TrimSpace(message.Metadata["sara_cycle_id"])
			out, err := proxy.Trace(ctx, cycleID, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.continuity.record@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			raw := strings.TrimSpace(message.Metadata["sara_record_json"])
			if raw == "" {
				return protocol.Result{}, errors.New("metadata.sara_record_json is required")
			}
			var record map[string]any
			if err := json.Unmarshal([]byte(raw), &record); err != nil {
				return protocol.Result{}, fmt.Errorf("metadata.sara_record_json: %w", err)
			}
			scopeUser, scopeAgent, err := trustedContinuityScope()
			if err != nil {
				return protocol.Result{}, err
			}
			if proxy.ProtectedContinuityMode() {
				if err := CheckContinuityRecordScope(record, scopeUser, scopeAgent); err != nil {
					return protocol.Result{}, err
				}
			}
			if err := EnrichContinuityRecord(record, scopeUser, scopeAgent, message.Operation, message.TraceID, message.CorrelationID, message.Metadata["continuity_relation_id"], nil, nil); err != nil {
				return protocol.Result{}, err
			}
			requireDurable := true
			if rawDurable := strings.TrimSpace(message.Metadata["sara_require_durable"]); rawDurable != "" {
				parsed, err := strconv.ParseBool(rawDurable)
				if err != nil {
					return protocol.Result{}, errors.New("metadata.sara_require_durable must be boolean")
				}
				requireDurable = parsed
			}
			if proxy.ProtectedContinuityMode() && !requireDurable {
				return protocol.Result{}, errors.New("CONTINUITY_DURABILITY_REQUIRED")
			}
			out, err := proxy.ContinuityRecord(ctx, record, requireDurable, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.continuity.recover@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			scopeUser, scopeAgent, err := trustedContinuityScope()
			if err != nil {
				return protocol.Result{}, err
			}
			if proxy.ProtectedContinuityMode() {
				for key, expected := range map[string]string{"sara_scope_user": scopeUser, "sara_scope_agent": scopeAgent} {
					if supplied := strings.TrimSpace(message.Metadata[key]); supplied != "" && supplied != expected {
						return protocol.Result{}, errors.New("CONTINUITY_SCOPE_DENIED")
					}
				}
			}
			includeClosed := false
			if raw := strings.TrimSpace(message.Metadata["sara_include_closed"]); raw != "" {
				parsed, err := strconv.ParseBool(raw)
				if err != nil {
					return protocol.Result{}, errors.New("metadata.sara_include_closed must be boolean")
				}
				includeClosed = parsed
			}
			limit := 20
			if raw := strings.TrimSpace(message.Metadata["sara_limit"]); raw != "" {
				parsed, err := strconv.Atoi(raw)
				if err != nil {
					return protocol.Result{}, errors.New("metadata.sara_limit must be integer")
				}
				limit = parsed
			}
			offset := 0
			if raw := strings.TrimSpace(message.Metadata["sara_offset"]); raw != "" {
				parsed, err := strconv.Atoi(raw)
				if err != nil {
					return protocol.Result{}, errors.New("metadata.sara_offset must be integer")
				}
				offset = parsed
			}
			out, err := proxy.ContinuityRecoverPage(ctx, scopeUser, scopeAgent, includeClosed, message.Metadata["sara_query"], limit, offset, message.Metadata["sara_snapshot_at"], message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
		{"sara.continuity.status@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.ContinuityStatus(ctx, message.CorrelationID)
			return proxy.saraResult(message, out, err)
		}},
	}

	for _, registration := range registrations {
		if err := e.Register(registration.name, registration.call); err != nil {
			return err
		}
	}
	return nil
}

func replaceContextValueWithHistory(target map[string]any, key string, value any) {
	if previous, exists := target[key]; exists && previous != nil {
		historyKey := key + "_history"
		history, ok := target[historyKey].([]any)
		if !ok {
			if prior, exists := target[historyKey]; exists {
				history = append(history, prior)
			}
		}
		history = append(history, previous)
		target[historyKey] = history
	}
	target[key] = value
}

func (p *SARAProxy) saraResult(message protocol.Message, payload map[string]any, err error) (protocol.Result, error) {
	metadata := map[string]string{
		"sara_transport":   "HTTP",
		"sara_result_json": "{}",
	}
	if p.MeshRouting != nil && p.MeshRouting.selected(message.Operation) {
		metadata["sara_transport"] = "SOUL_MESH_VIA_N01"
		metadata["sara_owner"] = "SARA"
		if err == nil {
			metadata["sara_transport_state"] = "VERIFIED_CORRELATED_RELAY"
		} else {
			metadata["sara_transport_state"] = "UNCONFIRMED"
		}
		if err != nil && strings.Contains(err.Error(), "SARA_MESH_ROUTE_LACUNA") {
			metadata["sara_transport_state"] = "NOT_DISPATCHED_LACUNA"
		}
	}
	if payload != nil {
		raw, marshalErr := json.Marshal(payload)
		if marshalErr != nil {
			return protocol.Result{}, marshalErr
		}
		metadata["sara_result_json"] = string(raw)
	}
	result := protocol.Result{
		TraceID:       message.TraceID,
		CorrelationID: message.CorrelationID,
		Source:        "N07.sara",
		Target:        message.Source,
		Status:        "ok",
		Metadata:      metadata,
	}
	if err != nil {
		result.Status = "error"
		result.Error = err.Error()
	}
	return result, err
}
