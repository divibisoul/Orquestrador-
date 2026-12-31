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

const LocalAgentFruitOperation = "agent.arsenal.local.fruit@1.0.0"
const localAgentPin = "c30b115286e000e98711fae5e85993547b73d826"
const localAgentBridgeHash = "7b4314a0add9afcc0fc93f3542990316a73127aa5f242277e60ffdf77b32f8fa"

type localAgentReceipt struct {
	Mode          string `json:"mode"`
	Value         int    `json:"value"`
	InputTokens   int    `json:"input_tokens"`
	OutputTokens  int    `json:"output_tokens"`
	Steps         int    `json:"steps"`
	Pin           string `json:"source_pin"`
	Model         string `json:"model"`
	ExternalTools int    `json:"external_tools"`
	PaidAPI       bool   `json:"paid_api"`
	State         string `json:"state"`
}
type localAgentFruit struct {
	FruitID     string            `json:"fruit_id"`
	Parent      string            `json:"parent_fruit,omitempty"`
	Producer    string            `json:"producer"`
	Consumer    string            `json:"consumer,omitempty"`
	Correlation string            `json:"correlation"`
	Input       int               `json:"input"`
	Addend      int               `json:"addend"`
	Receipt     localAgentReceipt `json:"actual_agent_receipt"`
	Scope       string            `json:"scope"`
	Transport   string            `json:"federation_transport"`
	Durable     bool              `json:"durable"`
}
type localAgentRecord struct {
	fruit    localAgentFruit
	expires  time.Time
	consumed bool
}
type localAgentFruitService struct {
	run          func(context.Context, string, int, int) (localAgentReceipt, error)
	audit        func(context.Context, []crewReceiptInput) (crewAuditReceipt, error)
	now          func() time.Time
	slots        chan struct{}
	records      map[string]localAgentRecord
	correlations map[string]time.Time
}

func newLocalAgentFruit(run func(context.Context, string, int, int) (localAgentReceipt, error)) *localAgentFruitService {
	return &localAgentFruitService{run: run, now: time.Now, slots: make(chan struct{}, 1), records: make(map[string]localAgentRecord), correlations: make(map[string]time.Time)}
}
func (s *localAgentFruitService) handle(ctx context.Context, m protocol.Message) (protocol.Result, error) {
	fail := func(code string) (protocol.Result, error) { return agentArsenalError(m, errors.New(code)) }
	if !isFederatedNucleus(m.Source) || m.CorrelationID == "" || len(m.CorrelationID) > 200 {
		return fail("LOCAL_AGENT_PEER_INVALID")
	}
	var in struct {
		Mode     string `json:"mode"`
		A        *int   `json:"a,omitempty"`
		B        *int   `json:"b,omitempty"`
		Consumer string `json:"consumer,omitempty"`
		Parent   string `json:"parent_fruit,omitempty"`
	}
	if decodeProfile(m.Metadata["local_agent_json"], &in) != nil {
		return fail("LOCAL_AGENT_INPUT_INVALID")
	}
	select {
	case s.slots <- struct{}{}:
		defer func() { <-s.slots }()
	default:
		return fail("LOCAL_AGENT_BUSY")
	}
	now := s.now()
	for id, r := range s.records {
		if !now.Before(r.expires) {
			delete(s.records, id)
		}
	}
	for id, t := range s.correlations {
		if !now.Before(t) {
			delete(s.correlations, id)
		}
	}
	key := m.Source + "\x00" + m.CorrelationID
	if _, ok := s.correlations[key]; ok {
		return fail("LOCAL_AGENT_CORRELATION_REPLAY")
	}
	if len(s.records) >= 64 || len(s.correlations) >= 64 {
		return fail("LOCAL_AGENT_CAPACITY")
	}
	f := localAgentFruit{Producer: m.Source, Correlation: m.CorrelationID, Parent: in.Parent, Scope: "BOUNDED_LOCAL_MODEL_ARITHMETIC", Transport: "SOUL_MESH"}
	switch in.Mode {
	case "produce":
		if in.Parent != "" || in.A == nil || in.B == nil || *in.A < 0 || *in.A > 9 || *in.B < 0 || *in.B > 9 || !isFederatedNucleus(in.Consumer) || in.Consumer == m.Source {
			return fail("LOCAL_AGENT_INPUT_INVALID")
		}
		f.Input, f.Addend, f.Consumer = *in.A, *in.B, in.Consumer
	case "consume":
		if in.A != nil || in.B != nil || in.Consumer != "" || !profileHex64.MatchString(in.Parent) {
			return fail("LOCAL_AGENT_INPUT_INVALID")
		}
		parent, ok := s.records[in.Parent]
		if !ok || parent.consumed || parent.fruit.Consumer != m.Source || parent.fruit.Producer == m.Source || parent.fruit.Correlation == m.CorrelationID {
			return fail("LOCAL_AGENT_PARENT_UNAVAILABLE")
		}
		f.Input, f.Addend = parent.fruit.Receipt.Value, 1
	default:
		return fail("LOCAL_AGENT_INPUT_INVALID")
	}
	// Reserve correlation even on failure; retry must be a new signed request.
	s.correlations[key] = now.Add(5 * time.Minute)
	receipt, e := s.run(ctx, in.Mode, f.Input, f.Addend)
	if e != nil {
		return fail("LOCAL_AGENT_NATIVE_EXECUTION_FAILED")
	}
	if receipt.Mode != in.Mode || receipt.Value != f.Input+f.Addend || receipt.Pin != localAgentPin || receipt.Model != "local-qwen" || receipt.State != "success" || receipt.ExternalTools != 0 || receipt.PaidAPI || receipt.InputTokens < 1 || receipt.InputTokens > 16000 || receipt.OutputTokens < 1 || receipt.OutputTokens > 256 || receipt.Steps < 1 || receipt.Steps > 4 {
		return fail("LOCAL_AGENT_RECEIPT_INVALID")
	}
	f.Receipt = receipt
	raw, e := json.Marshal(f)
	if e != nil {
		return fail("LOCAL_AGENT_RECEIPT_INVALID")
	}
	sum := sha256.Sum256(raw)
	f.FruitID = hex.EncodeToString(sum[:])
	if in.Mode == "consume" {
		parent := s.records[in.Parent]
		parent.consumed = true
		s.records[in.Parent] = parent
	}
	s.records[f.FruitID] = localAgentRecord{fruit: f, expires: now.Add(5 * time.Minute)}
	out, e := json.Marshal(f)
	if e != nil {
		return fail("LOCAL_AGENT_RECEIPT_INVALID")
	}
	return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal", Target: m.Source, Status: "ok", Metadata: map[string]string{"local_agent_json": string(out)}}, nil
}
func RegisterLocalAgentFruit(e *Engine) error {
	if os.Getenv("N07_LOCAL_AGENT_ENABLED") != "true" {
		return nil
	}
	python, bridge, key := os.Getenv("N07_LOCAL_AGENT_PYTHON"), os.Getenv("N07_LOCAL_AGENT_BRIDGE"), os.Getenv("SOUL_LOCAL_MODEL_TOKEN")
	if !filepath.IsAbs(python) || !filepath.IsAbs(bridge) || len(key) < 16 {
		return errors.New("LOCAL_AGENT_CONFIG_INVALID")
	}
	run := func(ctx context.Context, mode string, a, b int) (localAgentReceipt, error) {
		var receipt localAgentReceipt
		code, err := os.ReadFile(bridge)
		if err != nil || len(code) > 16384 {
			return receipt, errors.New("LOCAL_AGENT_BRIDGE_INVALID")
		}
		sum := sha256.Sum256(code)
		if hex.EncodeToString(sum[:]) != localAgentBridgeHash {
			return receipt, errors.New("LOCAL_AGENT_BRIDGE_INVALID")
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		payload, _ := json.Marshal(map[string]any{"mode": mode, "a": a, "b": b})
		cmd := exec.CommandContext(ctx, python, "-I", "-B", "-c", string(code))
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8", "HF_HUB_OFFLINE=1", "HF_HUB_DISABLE_TELEMETRY=1", "SOUL_LOCAL_MODEL_TOKEN=" + key}
		cmd.Stdin = bytes.NewReader(payload)
		out, err := cmd.Output()
		if err != nil || len(out) > 16384 {
			return receipt, errors.New("LOCAL_AGENT_RUN_FAILED")
		}
		if decodeProfile(strings.TrimSpace(string(out)), &receipt) != nil {
			return receipt, errors.New("LOCAL_AGENT_OUTPUT_INVALID")
		}
		return receipt, nil
	}
	s := newLocalAgentFruit(run)
	if err := configureNativeCrewAudit(s, python); err != nil {
		return err
	}
	if err := e.Register(LocalAgentFruitOperation, s.handle); err != nil {
		return err
	}
	if s.audit != nil {
		return e.Register(LocalCrewReceiptAuditOperation, s.handleAudit)
	}
	return nil
}
