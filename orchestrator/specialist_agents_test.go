package orchestrator

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

func newSpecialistTestEngine(t *testing.T) *Engine {
	t.Helper()
	neuralService, err := neural.New(8, .05)
	if err != nil { t.Fatal(err) }
	cortex, err := prefrontal.New(.1, 16)
	if err != nil { t.Fatal(err) }
	engine, err := New(neuralService, cortex, supergpu.New(nil))
	if err != nil { t.Fatal(err) }
	t.Cleanup(func() { _ = engine.Shutdown(context.Background()) })
	return engine
}

func registerSpecialistTestOperations(t *testing.T, engine *Engine, peers ...GeminiPeerCaller) {
	t.Helper()
	old := os.Getenv("SOUL_SPECIALIST_AGENT_CATALOG")
	if err := os.Setenv("SOUL_SPECIALIST_AGENT_CATALOG", "../integrations/specialist-agent-profiles.json"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if old == "" { _ = os.Unsetenv("SOUL_SPECIALIST_AGENT_CATALOG") } else { _ = os.Setenv("SOUL_SPECIALIST_AGENT_CATALOG", old) }
	})
	if err := RegisterSpecialistAgentOperations(engine, peers...); err != nil { t.Fatal(err) }
}

func TestSpecialistCatalogExposesTenDesignedProfiles(t *testing.T) {
	engine := newSpecialistTestEngine(t)
	registerSpecialistTestOperations(t, engine)
	message := protocol.NewMessage("N01", "N07", "command", SpecialistDescribeOperation, nil)
	result, err := engine.Submit(context.Background(), message)
	if err != nil { t.Fatal(err) }
	if result.CorrelationID != message.CorrelationID { t.Fatal("correlation id was not preserved") }
	var envelope struct {
		Catalog SpecialistCatalog `json:"catalog"`
		RuntimeState string `json:"runtimeState"`
		ExecutionClaim bool `json:"executionClaim"`
	}
	if err := json.Unmarshal([]byte(result.Metadata["catalog_json"]), &envelope); err != nil { t.Fatal(err) }
	if len(envelope.Catalog.Profiles) != 10 { t.Fatalf("expected ten profiles, got %d", len(envelope.Catalog.Profiles)) }
	if envelope.Catalog.PromptBaseRef != "integrations/specialist-agent-prompts/BASELINE.md" {
		t.Fatalf("unexpected baseline prompt reference: %s", envelope.Catalog.PromptBaseRef)
	}
	for _, profile := range envelope.Catalog.Profiles {
		if profile.SystemPromptRef == "" || len(profile.Functions) < 2 {
			t.Fatalf("profile is missing its prompt or specialist functions: %#v", profile)
		}
	}
	if envelope.RuntimeState != "DESIGNED_ONLY" || envelope.ExecutionClaim { t.Fatalf("unexpected runtime claims: %#v", envelope) }
}

func TestSpecialistPlanCreatesDependencyWavesWithoutExecutingAgents(t *testing.T) {
	engine := newSpecialistTestEngine(t)
	registerSpecialistTestOperations(t, engine)
	tasks := []SpecialistTask{
		{TaskID: "research", AgentID: "SOUL.research"},
		{TaskID: "neuro", AgentID: "SOUL.neuro"},
		{TaskID: "synthesis", AgentID: "SOUL.cognition", DependsOn: []string{"research", "neuro"}},
		{TaskID: "audit", AgentID: "SOUL.auditor", DependsOn: []string{"synthesis"}},
	}
	raw, err := json.Marshal(tasks)
	if err != nil { t.Fatal(err) }
	message := protocol.NewMessage("N01", "N07", "command", SpecialistPlanOperation, nil)
	message.Metadata = map[string]string{
		"objective": "Integrar neurociência, pesquisa e cognição com revisão independente",
		"tasks_json": string(raw),
		"max_parallel": "4",
	}
	result, err := engine.Submit(context.Background(), message)
	if err != nil { t.Fatal(err) }
	if result.CorrelationID != message.CorrelationID { t.Fatal("correlation id was not preserved") }
	var plan SpecialistPlan
	if err := json.Unmarshal([]byte(result.Metadata["plan_json"]), &plan); err != nil { t.Fatal(err) }
	if plan.ExecutionEligible || plan.ExecutionState != "NOT_EXECUTED" || plan.EvidenceState != "PROJECTED" {
		t.Fatalf("planner claimed execution: %#v", plan)
	}
	if len(plan.ParallelGroups) != 3 {
		t.Fatalf("expected three dependency waves, got %#v", plan.ParallelGroups)
	}
	if len(plan.ParallelGroups[0]) != 2 || plan.ParallelGroups[0][0] != "neuro" || plan.ParallelGroups[0][1] != "research" {
		t.Fatalf("independent work was not grouped deterministically: %#v", plan.ParallelGroups)
	}
	if plan.ParallelGroups[1][0] != "synthesis" || plan.ParallelGroups[2][0] != "audit" {
		t.Fatalf("dependencies were not respected: %#v", plan.ParallelGroups)
	}
	for _, step := range plan.OrderedTasks {
		if step.SystemPromptRef == "" || !strings.HasPrefix(step.SystemPromptRef, "integrations/specialist-agent-prompts/") {
			t.Fatalf("planned specialist did not resolve a prompt reference: %#v", step)
		}
	}
}

func TestSpecialistPlanRejectsUnknownAgentAndDependencyCycle(t *testing.T) {
	catalog, _, err := loadSpecialistCatalog()
	if err != nil { t.Fatal(err) }
	_, err = buildSpecialistPlan(catalog, []SpecialistTask{
		{TaskID: "x", AgentID: "SOUL.unknown"},
	}, "objective", "corr-1", "trace-1", 2)
	if err == nil { t.Fatal("unknown specialist must be rejected") }

	_, err = buildSpecialistPlan(catalog, []SpecialistTask{
		{TaskID: "a", AgentID: "SOUL.research", DependsOn: []string{"b"}},
		{TaskID: "b", AgentID: "SOUL.auditor", DependsOn: []string{"a"}},
	}, "objective", "corr-2", "trace-2", 2)
	if err == nil || err.Error() != "SPECIALIST_DEPENDENCY_CYCLE_DETECTED" {
		t.Fatalf("cycle was not rejected deterministically: %v", err)
	}
}

func TestSpecialistPlanRejectsDuplicateTasksAndSelfDependency(t *testing.T) {
	catalog, _, err := loadSpecialistCatalog()
	if err != nil { t.Fatal(err) }
	_, err = buildSpecialistPlan(catalog, []SpecialistTask{
		{TaskID: "a", AgentID: "SOUL.research"},
		{TaskID: "a", AgentID: "SOUL.auditor"},
	}, "objective", "corr-1", "trace-1", 2)
	if err == nil { t.Fatal("duplicate task IDs must be rejected") }

	_, err = buildSpecialistPlan(catalog, []SpecialistTask{
		{TaskID: "a", AgentID: "SOUL.research", DependsOn: []string{"a"}},
	}, "objective", "corr-2", "trace-2", 2)
	if err == nil { t.Fatal("self dependency must be rejected") }
}

type specialistModelPeerFake struct {
	Target string
	Capability string
	Payload map[string]any
	CorrelationID string
	Calls int
}

func (f *specialistModelPeerFake) CallWithCorrelation(_ context.Context, target, capability string, payload map[string]any, correlationID string) (map[string]any, error) {
	f.Target = target
	f.Capability = capability
	f.Payload = payload
	f.CorrelationID = correlationID
	f.Calls++
	return map[string]any{"payload": map[string]any{"text": "Análise especializada executada pelo modelo."}}, nil
}

func TestSpecialistExecutionUsesN02WithPromptAndNoTools(t *testing.T) {
	engine := newSpecialistTestEngine(t)
	oldEnabled := os.Getenv("SOUL_SPECIALIST_EXECUTION_ENABLED")
	if err := os.Setenv("SOUL_SPECIALIST_EXECUTION_ENABLED", "true"); err != nil { t.Fatal(err) }
	t.Cleanup(func() {
		if oldEnabled == "" { _ = os.Unsetenv("SOUL_SPECIALIST_EXECUTION_ENABLED") } else { _ = os.Setenv("SOUL_SPECIALIST_EXECUTION_ENABLED", oldEnabled) }
	})
	peer := &specialistModelPeerFake{}
	registerSpecialistTestOperations(t, engine, peer)
	message := protocol.NewMessage("N01", "N07", "command", SpecialistExecuteOperation, nil)
	message.Metadata = map[string]string{
		"agent_id": "SOUL.research",
		"task": "Avalie criticamente a hipótese e apresente evidências.",
		"context": "Contexto de teste sem dados pessoais.",
	}
	result, err := engine.Submit(context.Background(), message)
	if err != nil { t.Fatal(err) }
	if peer.Calls != 1 || peer.Target != "N02" || peer.Capability != "inference.specialist.generate" {
		t.Fatalf("specialist did not use canonical N02 generation: %#v", peer)
	}
	if peer.CorrelationID != message.CorrelationID { t.Fatal("model call correlation was not preserved") }
	if peer.Payload["specialistAgentId"] != "SOUL.research" { t.Fatalf("wrong specialist id: %#v", peer.Payload) }
	appendix, _ := peer.Payload["additionalSystemInstruction"].(string)
	if !strings.Contains(appendix, "## Regras de evidência") || !strings.Contains(appendix, "## Método obrigatório") {
		t.Fatal("baseline and specialist prompts were not composed")
	}
	if _, exists := peer.Payload["tools"]; exists { t.Fatal("native tools must not be passed to N02") }
	var execution struct {
		AgentID string `json:"agentId"`
		ExecutionState string `json:"executionState"`
		EvidenceState string `json:"evidenceState"`
		NativeToolsEnabled bool `json:"nativeToolsEnabled"`
		NativeToolCalls int `json:"nativeToolCalls"`
		OutputText string `json:"outputText"`
	}
	if err := json.Unmarshal([]byte(result.Metadata["execution_json"]), &execution); err != nil { t.Fatal(err) }
	if execution.AgentID != "SOUL.research" || execution.ExecutionState != "EXECUTED" || execution.EvidenceState != "UNMEASURABLE" {
		t.Fatalf("unexpected execution evidence state: %#v", execution)
	}
	if execution.NativeToolsEnabled || execution.NativeToolCalls != 0 || execution.OutputText == "" {
		t.Fatalf("unsafe or empty specialist result: %#v", execution)
	}
}

func TestSpecialistExecutionFailsClosedWhenDisabled(t *testing.T) {
	engine := newSpecialistTestEngine(t)
	oldEnabled := os.Getenv("SOUL_SPECIALIST_EXECUTION_ENABLED")
	_ = os.Unsetenv("SOUL_SPECIALIST_EXECUTION_ENABLED")
	t.Cleanup(func() {
		if oldEnabled == "" { _ = os.Unsetenv("SOUL_SPECIALIST_EXECUTION_ENABLED") } else { _ = os.Setenv("SOUL_SPECIALIST_EXECUTION_ENABLED", oldEnabled) }
	})
	peer := &specialistModelPeerFake{}
	registerSpecialistTestOperations(t, engine, peer)
	message := protocol.NewMessage("N01", "N07", "command", SpecialistExecuteOperation, nil)
	message.Metadata = map[string]string{"agent_id": "SOUL.research", "task": "test"}
	_, err := engine.Submit(context.Background(), message)
	if err == nil || err.Error() != "SPECIALIST_EXECUTION_DISABLED" {
		t.Fatalf("expected fail-closed execution gate, got %v", err)
	}
	if peer.Calls != 0 { t.Fatal("disabled specialist execution must not call the model") }
}
