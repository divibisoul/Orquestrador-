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
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const RufloRegistryAuditOperation = "agent.arsenal.ruflo.registry.audit@1.0.0"
const rufloRegistryPin = "27982983ea6cdc4767c0b6614a4ad9a9d9497cce"
const rufloRegistryBridgeHash = "897b13825370ccf36e95b218ebcfe5d1edc65e1cade01b68438f3908d7c43186"
const rufloRegistryScope = "NATIVE_RUFLO_SHADOW_REGISTRY_LIFECYCLE_NOT_AGENT_EXECUTION"

type rufloRegistryInput struct {
	AgentID                string   `json:"agent_id"`
	Role                   string   `json:"role"`
	TaskID                 string   `json:"task_id"`
	RegisteredCapabilities []string `json:"registered_capabilities"`
}
type rufloRegistryReceipt struct {
	SourcePin               string   `json:"source_pin"`
	AgentID                 string   `json:"agent_id"`
	OriginalRole            string   `json:"original_role"`
	TaskID                  string   `json:"task_id"`
	RegisteredCapabilities  []string `json:"registered_capabilities"`
	DefaultDefinitions      int      `json:"default_definitions"`
	DefaultActive           int      `json:"default_active"`
	SpawnedStatus           string   `json:"spawned_status"`
	ActiveStatus            string   `json:"active_status"`
	CompletedStatus         string   `json:"completed_status"`
	CompletedCount          int      `json:"completed_count"`
	TaskMatched             bool     `json:"task_matched"`
	HealthyAfterHeartbeat   bool     `json:"healthy_after_heartbeat"`
	ShadowTerminated        bool     `json:"shadow_terminated"`
	UnhealthyAfterTerminate bool     `json:"unhealthy_after_terminate"`
	DefinitionRetained      bool     `json:"definition_retained"`
	Events                  []string `json:"events"`
	Denied                  []string `json:"denied"`
	ModelLaunched           bool     `json:"model_launched"`
	PaidAPI                 bool     `json:"paid_api"`
	Durable                 bool     `json:"durable"`
	Scope                   string   `json:"scope"`
}

func rufloProjection(id string, operations []string, source, correlation string) (rufloRegistryInput, error) {
	var out rufloRegistryInput
	if !isFederatedNucleus(source) || correlation == "" || len(correlation) > 200 {
		return out, errors.New("RUFLO_REGISTRY_PEER_INVALID")
	}
	for _, d := range N07Agents() {
		if d.ID != id {
			continue
		}
		registered := map[string]bool{}
		for _, op := range operations {
			registered[op] = true
		}
		seen := map[string]bool{}
		caps := []string{}
		declared := append(append([]string{}, d.Capabilities...), d.OptionalCapabilities...)
		for _, cap := range declared {
			name, version, err := splitOperation(cap)
			if err != nil {
				continue
			}
			canonical := cap
			if version == "" {
				// Match the engine's version selection for its unversioned alias.
				best := ""
				for _, op := range operations {
					n, v, err := splitOperation(op)
					if err == nil && n == name && v != "" && (best == "" || semverGreater(v, best)) {
						best = v
					}
				}
				canonical = name + "@" + best
			}
			if registered[canonical] && !seen[canonical] {
				caps = append(caps, canonical)
				seen[canonical] = true
			}
		}
		sort.Strings(caps)
		task := sha256.Sum256([]byte(source + "\x00" + correlation + "\x00" + id))
		return rufloRegistryInput{AgentID: id, Role: d.Role, TaskID: "task-" + hex.EncodeToString(task[:]), RegisteredCapabilities: caps}, nil
	}
	return out, errors.New("RUFLO_REGISTRY_AGENT_UNKNOWN")
}
func rufloReceiptValid(in rufloRegistryInput, r rufloRegistryReceipt) bool {
	return r.SourcePin == rufloRegistryPin && r.AgentID == in.AgentID && r.OriginalRole == in.Role && r.TaskID == in.TaskID && reflect.DeepEqual(r.RegisteredCapabilities, in.RegisteredCapabilities) && r.DefaultDefinitions == 15 && r.DefaultActive == 0 && r.SpawnedStatus == "idle" && r.ActiveStatus == "active" && r.CompletedStatus == "idle" && r.CompletedCount == 1 && r.TaskMatched && r.HealthyAfterHeartbeat && r.ShadowTerminated && r.UnhealthyAfterTerminate && r.DefinitionRetained && !r.ModelLaunched && !r.PaidAPI && !r.Durable && r.Scope == rufloRegistryScope && reflect.DeepEqual(r.Events, []string{"agent:spawned", "agent:status-changed", "agent:status-changed", "agent:status-changed"}) && reflect.DeepEqual(r.Denied, []string{"duplicate_registration", "duplicate_spawn", "busy_assignment", "terminate_active", "wrong_completion"})
}
func RegisterRufloRegistryAudit(e *Engine) error {
	if os.Getenv("N07_RUFLO_REGISTRY_ENABLED") != "true" {
		return nil
	}
	node, loader, bridge, source := os.Getenv("N07_RUFLO_NODE"), os.Getenv("N07_RUFLO_TS_LOADER"), os.Getenv("N07_RUFLO_BRIDGE"), os.Getenv("N07_RUFLO_SOURCE")
	for _, p := range []string{node, loader, bridge, source} {
		if !filepath.IsAbs(p) {
			return errors.New("RUFLO_REGISTRY_CONFIG_INVALID")
		}
	}
	slots := make(chan struct{}, 1)
	return e.Register(RufloRegistryAuditOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		fail := func(code string) (protocol.Result, error) { return agentArsenalError(m, errors.New(code)) }
		var in struct {
			AgentID string `json:"agent_id"`
		}
		if decodeProfile(m.Metadata["ruflo_registry_json"], &in) != nil {
			return fail("RUFLO_REGISTRY_INPUT_INVALID")
		}
		projection, err := rufloProjection(in.AgentID, e.Operations(), m.Source, m.CorrelationID)
		if err != nil {
			return fail(err.Error())
		}
		select {
		case slots <- struct{}{}:
			defer func() { <-slots }()
		default:
			return fail("RUFLO_REGISTRY_BUSY")
		}
		code, err := os.ReadFile(bridge)
		if err != nil || len(code) > 16384 {
			return fail("RUFLO_REGISTRY_BRIDGE_INVALID")
		}
		sum := sha256.Sum256(code)
		if hex.EncodeToString(sum[:]) != rufloRegistryBridgeHash {
			return fail("RUFLO_REGISTRY_BRIDGE_INVALID")
		}
		ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
		defer cancel()
		raw, _ := json.Marshal(projection)
		cmd := exec.CommandContext(ctx, node, "--import", loader, "--input-type=module", "-e", string(code), "--", "audit", source)
		cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8", "NODE_ENV=production", "TSX_DISABLE_CACHE=1"}
		cmd.Stdin = bytes.NewReader(raw)
		out, err := cmd.Output()
		if err != nil || len(out) > 16384 {
			return fail("RUFLO_REGISTRY_NATIVE_FAILED")
		}
		var r rufloRegistryReceipt
		if decodeProfile(strings.TrimSpace(string(out)), &r) != nil || !rufloReceiptValid(projection, r) {
			return fail("RUFLO_REGISTRY_RECEIPT_INVALID")
		}
		return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal", Target: m.Source, Status: "ok", Metadata: map[string]string{"ruflo_registry_json": strings.TrimSpace(string(out))}}, nil
	})
}
