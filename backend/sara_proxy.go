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

	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
)

// SARAProxy is the N07 -> SARA service boundary.
// It does not reproduce SARA internals; it transports requests/results.
type SARAProxy struct {
	BaseURL string
	Token   string
	Client  *http.Client
	Timeout time.Duration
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
	return p != nil && p.BaseURL != "" && p.Token != ""
}

func (p *SARAProxy) request(ctx context.Context, method, path string, body any, correlationID string, out *map[string]any) error {
	if p == nil || !p.Configured() {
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

func (p *SARAProxy) PublishVagus(ctx context.Context, event map[string]any, correlationID string) (map[string]any, error) {
	var out map[string]any
	if event == nil {
		return nil, errors.New("Vagus event is required")
	}
	if err := p.request(ctx, http.MethodPost, "/v1/vagus", event, correlationID, &out); err != nil {
		return nil, err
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

func (p *SARAProxy) CCRODescribe(ctx context.Context, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodGet, "/v1/ccro/state", nil, correlationID, &out)
	return out, err
}

func (p *SARAProxy) CCROValidate(ctx context.Context, correlationID string) (map[string]any, error) {
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/ccro/validate", map[string]any{}, correlationID, &out)
	return out, err
}

func (p *SARAProxy) CCROTransition(ctx context.Context, currentState, nextState string, evidence map[string]any, correlationID string) (map[string]any, error) {
	currentState = strings.TrimSpace(currentState)
	nextState = strings.TrimSpace(nextState)
	if currentState == "" || nextState == "" || len(evidence) == 0 {
		return nil, errors.New("current state, next state and evidence are required")
	}
	body := map[string]any{
		"current_state": currentState,
		"next_state":    nextState,
		"evidence":      evidence,
	}
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/ccro/transition", body, correlationID, &out)
	return out, err
}

func (p *SARAProxy) CCROReopen(ctx context.Context, currentState, targetState, reason string, provenanceRefs []string, correlationID string) (map[string]any, error) {
	currentState = strings.TrimSpace(currentState)
	targetState = strings.TrimSpace(targetState)
	reason = strings.TrimSpace(reason)
	if currentState == "" || targetState == "" || reason == "" || len(provenanceRefs) == 0 {
		return nil, errors.New("current state, target state, reason and provenance references are required")
	}
	body := map[string]any{
		"current_state":   currentState,
		"target_state":    targetState,
		"reason":          reason,
		"provenance_refs": provenanceRefs,
	}
	var out map[string]any
	err := p.request(ctx, http.MethodPost, "/v1/ccro/reopen", body, correlationID, &out)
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
			out, err := proxy.Cycle(ctx, input, cycleID, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.audit@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			input := strings.TrimSpace(message.Metadata["sara_input"])
			if input == "" {
				return protocol.Result{}, errors.New("metadata.sara_input is required")
			}
			out, err := proxy.Audit(ctx, input, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.regenerate@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			input := strings.TrimSpace(message.Metadata["sara_input"])
			if input == "" {
				return protocol.Result{}, errors.New("metadata.sara_input is required")
			}
			out, err := proxy.Regenerate(ctx, input, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.state@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.State(ctx, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.capabilities@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.Capabilities(ctx, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.trace@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			cycleID := strings.TrimSpace(message.Metadata["sara_cycle_id"])
			out, err := proxy.Trace(ctx, cycleID, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.ccro.describe@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.CCRODescribe(ctx, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.ccro.validate@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.CCROValidate(ctx, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.ccro.transition@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			currentState := strings.TrimSpace(message.Metadata["sara_ccro_current_state"])
			nextState := strings.TrimSpace(message.Metadata["sara_ccro_next_state"])
			rawEvidence := strings.TrimSpace(message.Metadata["sara_ccro_evidence_json"])
			if currentState == "" || nextState == "" || rawEvidence == "" {
				return protocol.Result{}, errors.New("metadata.sara_ccro_current_state, sara_ccro_next_state and sara_ccro_evidence_json are required")
			}
			var evidence map[string]any
			if err := json.Unmarshal([]byte(rawEvidence), &evidence); err != nil || len(evidence) == 0 {
				return protocol.Result{}, errors.New("metadata.sara_ccro_evidence_json must be a non-empty JSON object")
			}
			out, err := proxy.CCROTransition(ctx, currentState, nextState, evidence, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.ccro.reopen@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			currentState := strings.TrimSpace(message.Metadata["sara_ccro_current_state"])
			targetState := strings.TrimSpace(message.Metadata["sara_ccro_target_state"])
			reason := strings.TrimSpace(message.Metadata["sara_ccro_reason"])
			rawRefs := strings.TrimSpace(message.Metadata["sara_ccro_provenance_refs_json"])
			if currentState == "" || targetState == "" || reason == "" || rawRefs == "" {
				return protocol.Result{}, errors.New("CCRO reopening metadata is incomplete")
			}
			var provenanceRefs []string
			if err := json.Unmarshal([]byte(rawRefs), &provenanceRefs); err != nil || len(provenanceRefs) == 0 {
				return protocol.Result{}, errors.New("metadata.sara_ccro_provenance_refs_json must be a non-empty JSON array")
			}
			out, err := proxy.CCROReopen(ctx, currentState, targetState, reason, provenanceRefs, message.CorrelationID)
			return saraResult(message, out, err)
		}},
	}

	for _, registration := range registrations {
		if err := e.Register(registration.name, registration.call); err != nil {
			return err
		}
	}
	return nil
}

func saraResult(message protocol.Message, payload map[string]any, err error) (protocol.Result, error) {
	metadata := map[string]string{
		"sara_transport":   "HTTP",
		"sara_result_json": "{}",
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
