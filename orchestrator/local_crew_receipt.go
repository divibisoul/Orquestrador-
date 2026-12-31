package orchestrator

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const LocalCrewReceiptAuditOperation = "agent.arsenal.crew.receipt.audit@1.0.0"
const crewCurrentPin = "8078f9130c35a47be95d4a55bf1d73b3fd44fc88"
const crewHistoricalPin = "fbcf2de39d3f8252500b74a0751b92c5774c751b"
const crewAuditScope = "NATIVE_CREWAI_OUTPUT_PRIMITIVES_ON_SERVER_RECEIPTS"
const crewAuditBridgeHash = "ddb6a8ddc3091432fa50989e6e6d1ac4a5bfea16c9d0c4b526a83d5989643349"

type crewReceiptInput struct {
	Agent        string `json:"agent"`
	Value        int    `json:"value"`
	InputTokens  int    `json:"input_tokens"`
	OutputTokens int    `json:"output_tokens"`
}
type crewAuditReceipt struct {
	SourcePin          string `json:"source_pin"`
	HistoricalPin      string `json:"historical_pin"`
	TaskCount          int    `json:"task_count"`
	PromptTokens       int    `json:"prompt_tokens"`
	CompletionTokens   int    `json:"completion_tokens"`
	TotalTokens        int    `json:"total_tokens"`
	SuccessfulRequests int    `json:"successful_requests"`
	HasToolFailures    bool   `json:"has_tool_failures"`
	FailureCount       int    `json:"failure_count"`
	CrewKickoff        bool   `json:"crew_kickoff"`
	PaidAPI            bool   `json:"paid_api"`
	Scope              string `json:"scope"`
}

func (s *localAgentFruitService) handleAudit(ctx context.Context, m protocol.Message) (protocol.Result, error) {
	fail := func(code string) (protocol.Result, error) { return agentArsenalError(m, errors.New(code)) }
	if !isFederatedNucleus(m.Source) || m.CorrelationID == "" || len(m.CorrelationID) > 200 || s.audit == nil {
		return fail("CREW_RECEIPT_PEER_OR_CONFIG_INVALID")
	}
	var in struct {
		Child string `json:"child_fruit"`
	}
	if decodeProfile(m.Metadata["crew_receipt_json"], &in) != nil || !profileHex64.MatchString(in.Child) {
		return fail("CREW_RECEIPT_INPUT_INVALID")
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return fail("LOCAL_AGENT_BUSY")
	}
	now := s.now()
	for k, t := range s.correlations {
		if !now.Before(t) {
			delete(s.correlations, k)
		}
	}
	key := m.Source + "\x00" + m.CorrelationID
	if _, ok := s.correlations[key]; ok {
		return fail("LOCAL_AGENT_CORRELATION_REPLAY")
	}
	if len(s.correlations) >= 64 {
		return fail("LOCAL_AGENT_CAPACITY")
	}
	child, ok := s.records[in.Child]
	if !ok || !now.Before(child.expires) || child.fruit.Parent == "" || child.fruit.Receipt.Mode != "consume" {
		return fail("CREW_RECEIPT_PAIR_UNAVAILABLE")
	}
	parent, ok := s.records[child.fruit.Parent]
	if !ok || !now.Before(parent.expires) || !parent.consumed || parent.fruit.Consumer != child.fruit.Producer || parent.fruit.Producer == child.fruit.Producer || parent.fruit.Receipt.Mode != "produce" || child.fruit.Input != parent.fruit.Receipt.Value {
		return fail("CREW_RECEIPT_PAIR_UNAVAILABLE")
	}
	if m.Source != parent.fruit.Producer && m.Source != child.fruit.Producer {
		return fail("CREW_RECEIPT_PARTICIPANT_REQUIRED")
	}
	s.correlations[key] = now.Add(5 * time.Minute)
	rows := []crewReceiptInput{{parent.fruit.Producer, parent.fruit.Receipt.Value, parent.fruit.Receipt.InputTokens, parent.fruit.Receipt.OutputTokens}, {child.fruit.Producer, child.fruit.Receipt.Value, child.fruit.Receipt.InputTokens, child.fruit.Receipt.OutputTokens}}
	receipt, err := s.audit(ctx, rows)
	if err != nil {
		return fail("CREW_RECEIPT_NATIVE_FAILED")
	}
	prompt := rows[0].InputTokens + rows[1].InputTokens
	output := rows[0].OutputTokens + rows[1].OutputTokens
	if receipt.SourcePin != crewCurrentPin || receipt.HistoricalPin != crewHistoricalPin || receipt.TaskCount != 2 || receipt.PromptTokens != prompt || receipt.CompletionTokens != output || receipt.TotalTokens != prompt+output || receipt.SuccessfulRequests != 2 || receipt.HasToolFailures || receipt.FailureCount != 0 || receipt.CrewKickoff || receipt.PaidAPI || receipt.Scope != crewAuditScope {
		return fail("CREW_RECEIPT_NATIVE_MISMATCH")
	}
	out, err := json.Marshal(map[string]any{"parent_fruit": parent.fruit.FruitID, "child_fruit": child.fruit.FruitID, "participants": []string{rows[0].Agent, rows[1].Agent}, "receipt": receipt, "durable": false, "audit_only": true})
	if err != nil {
		return fail("CREW_RECEIPT_OUTPUT_INVALID")
	}
	return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal", Target: m.Source, Status: "ok", Metadata: map[string]string{"crew_receipt_json": string(out)}}, nil
}
func configureNativeCrewAudit(s *localAgentFruitService, python string) error {
	if os.Getenv("N07_LOCAL_CREW_AUDIT_ENABLED") != "true" {
		return nil
	}
	bridge, source := os.Getenv("N07_LOCAL_CREW_AUDIT_BRIDGE"), os.Getenv("N07_LOCAL_CREW_AUDIT_SOURCE")
	if !filepath.IsAbs(bridge) || !filepath.IsAbs(source) {
		return errors.New("CREW_RECEIPT_CONFIG_INVALID")
	}
	s.audit = func(ctx context.Context, rows []crewReceiptInput) (crewAuditReceipt, error) {
		var receipt crewAuditReceipt
		code, err := os.ReadFile(bridge)
		if err != nil || len(code) > 16384 {
			return receipt, errors.New("CREW_RECEIPT_BRIDGE_INVALID")
		}
		sum := sha256.Sum256(code)
		if hex.EncodeToString(sum[:]) != crewAuditBridgeHash {
			return receipt, errors.New("CREW_RECEIPT_BRIDGE_INVALID")
		}
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		raw, _ := json.Marshal(rows)
		cmd := exec.CommandContext(ctx, python, "-I", "-B", "-c", string(code), source)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8", "HF_HUB_OFFLINE=1", "HF_HUB_DISABLE_TELEMETRY=1"}
		cmd.Stdin = bytes.NewReader(raw)
		out, err := cmd.Output()
		if err != nil || len(out) > 8192 || decodeProfile(strings.TrimSpace(string(out)), &receipt) != nil {
			return receipt, errors.New("CREW_RECEIPT_NATIVE_FAILED")
		}
		return receipt, nil
	}
	return nil
}
