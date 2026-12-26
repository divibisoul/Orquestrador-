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
	"os"
	"strconv"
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

func (p *SARAProxy) ContinuityRecoverAll(ctx context.Context, scopeUser, scopeAgent string, includeClosed bool, query string, correlationID string) (map[string]any, error) {
	const pageSize = 100
	const maxPages = 10
	var allRecords []any
	var lastPage map[string]any
	offset := 0
	snapshotAt := ""
	totalCount := -1
	pagesFetched := 0
	for pageNumber := 0; pageNumber < maxPages; pageNumber++ {
		page, err := p.ContinuityRecoverPage(ctx, scopeUser, scopeAgent, includeClosed, query, pageSize, offset, snapshotAt, correlationID)
		if err != nil {
			return nil, err
		}
		lastPage = page
		pagesFetched++
		pageSnapshot, ok := page["snapshot_at"].(string)
		if !ok || strings.TrimSpace(pageSnapshot) == "" {
			return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: SARA response omitted snapshot_at")
		}
		if snapshotAt == "" {
			snapshotAt = pageSnapshot
		} else if snapshotAt != pageSnapshot {
			return nil, errors.New("CONTINUITY_RECOVERY_SNAPSHOT_CHANGED")
		}
		integrityVerified, ok := page["integrity_verified"].(bool)
		if !ok || !integrityVerified {
			return nil, errors.New("CONTINUITY_RECOVERY_INTEGRITY_UNVERIFIED")
		}
		scope, ok := page["scope"].(map[string]any)
		if !ok || scope["scope_user"] != scopeUser || scope["scope_agent"] != scopeAgent {
			return nil, errors.New("CONTINUITY_RECOVERY_SCOPE_MISMATCH")
		}
		pageOffset, ok := page["offset"].(float64)
		if !ok {
			if raw, okInt := page["offset"].(int); okInt {
				pageOffset, ok = float64(raw), true
			}
		}
		if !ok || int(pageOffset) != offset {
			return nil, errors.New("CONTINUITY_RECOVERY_OFFSET_MISMATCH")
		}
		pageRecords, ok := page["records"].([]any)
		if !ok {
			return nil, errors.New("continuity recovery response records must be an array")
		}
		pageCount, ok := page["recovered_count"].(float64)
		if !ok {
			if raw, okInt := page["recovered_count"].(int); okInt {
				pageCount, ok = float64(raw), true
			}
		}
		if !ok || int(pageCount) != len(pageRecords) {
			return nil, errors.New("CONTINUITY_RECOVERY_COUNT_MISMATCH")
		}
		allRecords = append(allRecords, pageRecords...)
		rawTotal, hasTotal := page["total_count"].(float64)
		if !hasTotal {
			if rawInt, okInt := page["total_count"].(int); okInt {
				rawTotal, hasTotal = float64(rawInt), true
			}
		}
		if !hasTotal {
			return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: SARA response omitted total_count")
		}
		if totalCount < 0 {
			totalCount = int(rawTotal)
		} else if totalCount != int(rawTotal) {
			return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: total_count changed between pages")
		}
		if totalCount > pageSize*maxPages {
			return nil, fmt.Errorf("CONTINUITY_RECOVERY_INCOMPLETE: %d open records exceed the safe preflight ceiling", totalCount)
		}
		truncated, hasTruncated := page["truncated"].(bool)
		if !hasTruncated {
			return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: SARA response omitted truncation state")
		}
		if !truncated {
			break
		}
		nextOffset, ok := page["next_offset"].(float64)
		if !ok {
			if raw, okInt := page["next_offset"].(int); okInt {
				nextOffset = float64(raw)
				ok = true
			}
		}
		if !ok || int(nextOffset) <= offset {
			return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: pagination cursor did not advance")
		}
		offset = int(nextOffset)
		if pageNumber == maxPages-1 {
			return nil, fmt.Errorf("CONTINUITY_RECOVERY_INCOMPLETE: more than %d pages remain", maxPages)
		}
	}
	if lastPage == nil {
		return nil, errors.New("CONTINUITY_RECOVERY_EMPTY_RESPONSE")
	}
	lastPage["records"] = allRecords
	lastPage["recovered_count"] = len(allRecords)
	lastPage["total_count"] = totalCount
	lastPage["truncated"] = false
	lastPage["next_offset"] = nil
	lastPage["pages_fetched"] = pagesFetched
	lastPage["recovery_complete"] = len(allRecords) == totalCount
	if !lastPage["recovery_complete"].(bool) {
		return nil, errors.New("CONTINUITY_RECOVERY_INCOMPLETE: recovered count does not match total count")
	}
	return lastPage, nil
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

func trustedContinuityScope() (string, string, error) {
	user := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_USER"))
	if user == "" {
		return "", "", errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: SOUL_CONTINUITY_SCOPE_USER is required")
	}
	agent := strings.TrimSpace(os.Getenv("SOUL_CONTINUITY_SCOPE_AGENT"))
	if agent == "" {
		agent = "SOUL.N07"
	}
	if len(user) > 256 || len(agent) > 128 {
		return "", "", errors.New("CONTINUITY_SCOPE_INVALID: deployment scope exceeds SARA limits")
	}
	return user, agent, nil
}

func preserveContinuityRequestValue(target map[string]any, key string, value any) {
	if value == nil {
		return
	}
	historyKey := key + "_history"
	history, _ := target[historyKey].([]any)
	history = append(history, map[string]any{
		"value":               value,
		"source":              "REQUEST_PAYLOAD",
		"verification_state":  "UNVERIFIED",
	})
	target[historyKey] = history
}

func setTrustedContinuityValue(target map[string]any, key string, value any, provenance string) {
	if previous, exists := target[key]; exists {
		preserveContinuityRequestValue(target, key, previous)
	}
	target[key] = value
	target[key+"_provenance"] = provenance
}

func markContinuityRequestValueUnverified(target map[string]any, key string) {
	if _, exists := target[key]; exists {
		target[key+"_provenance"] = "REQUEST_PAYLOAD_UNVERIFIED"
	}
}

// EnrichContinuityRecord preserves caller payloads as unverified history while
// applying deployment-owned scope and execution-derived provenance.
func EnrichContinuityRecord(
	record map[string]any,
	scopeUser, scopeAgent, operation, traceID, correlationID, relationID string,
	fieldSnapshot, recovery map[string]any,
) error {
	if record == nil {
		return errors.New("continuity record is required")
	}
	if strings.TrimSpace(scopeUser) == "" || strings.TrimSpace(scopeAgent) == "" {
		return errors.New("CONTINUITY_SCOPE_NOT_CONFIGURED: trusted deployment scope is required")
	}

	setTrustedContinuityValue(record, "scope_user", scopeUser, "TRUSTED_DEPLOYMENT_CONFIGURATION")
	setTrustedContinuityValue(record, "scope_agent", scopeAgent, "TRUSTED_DEPLOYMENT_CONFIGURATION")
	setTrustedContinuityValue(record, "source", "N07:"+operation, "N07_EXECUTION")
	setTrustedContinuityValue(record, "source_ref", traceID, "N07_TRACE")
	setTrustedContinuityValue(record, "correlation_id", correlationID, "N07_CORRELATION")

	if strings.TrimSpace(relationID) != "" {
		setTrustedContinuityValue(record, "relation_id", strings.TrimSpace(relationID), "REQUEST_RELATION_METADATA")
	} else {
		markContinuityRequestValueUnverified(record, "relation_id")
	}

	relationContext, ok := record["relation_context"].(map[string]any)
	if !ok {
		if existing, exists := record["relation_context"]; exists && existing != nil {
			return errors.New("continuity record relation_context must be an object")
		}
		relationContext = make(map[string]any)
	}
	participants := []any{
		map[string]any{"id": scopeUser, "role": "user", "provenance": "TRUSTED_DEPLOYMENT_CONFIGURATION"},
		map[string]any{"id": scopeAgent, "role": "agent", "provenance": "TRUSTED_DEPLOYMENT_CONFIGURATION"},
	}
	setTrustedContinuityValue(relationContext, "participants", participants, "N07_EXECUTION_CONTEXT")
	setTrustedContinuityValue(relationContext, "n07_operation", operation, "N07_EXECUTION")
	setTrustedContinuityValue(relationContext, "correlation_id", correlationID, "N07_CORRELATION")

	if fieldSnapshot != nil {
		setTrustedContinuityValue(relationContext, "soul_field_snapshot", fieldSnapshot, "N07_PREFLIGHT_DISCOVERY")
	} else {
		markContinuityRequestValueUnverified(relationContext, "soul_field_snapshot")
	}
	if recovery != nil {
		setTrustedContinuityValue(relationContext, "continuity_recovery", recovery, "N07_PREFLIGHT_RECOVERY")
	} else {
		markContinuityRequestValueUnverified(relationContext, "continuity_recovery")
	}
	record["relation_context"] = relationContext
	return nil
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
			// The record payload is untrusted input; preserve it as provenance
			// history while applying deployment-owned scope and execution context.
			if err := EnrichContinuityRecord(
				record, scopeUser, scopeAgent, message.Operation, message.TraceID,
				message.CorrelationID, message.Metadata["continuity_relation_id"], nil, nil,
			); err != nil {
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
			out, err := proxy.ContinuityRecord(ctx, record, requireDurable, message.CorrelationID)
			return saraResult(message, out, err)
		}},
		{"sara.continuity.recover@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			scopeUser, scopeAgent, err := trustedContinuityScope()
			if err != nil {
				return protocol.Result{}, err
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
			return saraResult(message, out, err)
		}},
		{"sara.continuity.status@1.0.0", func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
			out, err := proxy.ContinuityStatus(ctx, message.CorrelationID)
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
