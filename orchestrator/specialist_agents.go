package orchestrator

import (
	"context"
	"encoding/json"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

const (
	SpecialistDescribeOperation = "soul.specialists.describe@1.0.0"
	SpecialistPlanOperation       = "soul.specialists.plan@1.0.0"
	SpecialistExecuteOperation    = "soul.specialists.execute@1.0.0"
	SpecialistApplyAuditOperation = "soul.specialists.audit.apply@1.0.0"
	SpecialistStatusOperation    = "soul.specialists.status@1.0.0"
	SpecialistCatalogSchema       = "soul-specialist-agent-catalog/1.0"
	SpecialistPlanSchema        = "soul-specialist-plan/1.0"
)

type SpecialistAcademicStandard struct {
	Target         string `json:"target"`
	CredentialClaim bool   `json:"credentialClaim"`
	Validation     string `json:"validation"`
}

type SpecialistResourceLimits struct {
	Concurrency   int `json:"concurrency"`
	MaxAttempts   int `json:"maxAttempts"`
	MaxToolCalls  int `json:"maxToolCalls"`
	MaxDurationMS int `json:"maxDurationMs"`
}

type SpecialistProfile struct {
	ID               string                     `json:"id"`
	Name             string                     `json:"name"`
	Discipline       string                     `json:"discipline"`
	HostNucleus      string                     `json:"hostNucleus"`
	AuthorityMode    string                     `json:"authorityMode"`
	Lifecycle        string                     `json:"lifecycle"`
	EvidenceState    string                     `json:"evidenceState"`
	ExecutionMode    string                     `json:"executionMode"`
	Functions        []string                   `json:"functions"`
	AcademicStandard SpecialistAcademicStandard `json:"academicStandard"`
	AllowedTools     []string                   `json:"allowedTools"`
	ResourceLimits   SpecialistResourceLimits   `json:"resourceLimits"`
	ResearchStandard string                     `json:"researchStandard"`
	SystemPromptRef  string                     `json:"systemPromptRef"`
}

type SpecialistCoordinator struct {
	ID                       string `json:"id"`
	Nucleus                  string `json:"nucleus"`
	Authority                string `json:"authority"`
	ReuseExistingResident    string `json:"reuseExistingResidentAgent"`
	CreatesNewWorker         bool   `json:"createsNewWorker"`
}

type SpecialistCatalog struct {
	Schema      string                `json:"schema"`
	Version     string                `json:"version"`
	System        string                `json:"system"`
	PromptBaseRef string                `json:"promptBaseRef"`
	Coordinator   SpecialistCoordinator `json:"coordinator"`
	Profiles    []SpecialistProfile   `json:"profiles"`
}

type SpecialistTask struct {
	TaskID             string   `json:"taskId"`
	AgentID            string   `json:"agentId"`
	DependsOn          []string `json:"dependsOn,omitempty"`
	InputRef           string   `json:"inputRef,omitempty"`
	AcceptanceCriteria []string `json:"acceptanceCriteria,omitempty"`
}

type SpecialistAgentStatus struct {
	AgentID             string   `json:"agentId"`
	Lifecycle           string   `json:"lifecycle"`
	EvidenceState       string   `json:"evidenceState"`
	HealthState         string   `json:"healthState"`
	LastCorrelationID   string   `json:"lastCorrelationId,omitempty"`
	LastReportHash      string   `json:"lastReportHash,omitempty"`
	FindingCodes        []string `json:"findingCodes,omitempty"`
	UpdatedAt           string   `json:"updatedAt,omitempty"`
	RecoveryRequired    bool     `json:"recoveryRequired"`
	Durability          string   `json:"durability"`
}

type SpecialistAgentSupervisor struct {
	mu       sync.RWMutex
	profiles map[string]SpecialistProfile
	states   map[string]SpecialistAgentStatus
}

func NewSpecialistAgentSupervisor(catalog SpecialistCatalog) *SpecialistAgentSupervisor {
	supervisor := &SpecialistAgentSupervisor{
		profiles: make(map[string]SpecialistProfile, len(catalog.Profiles)),
		states:   make(map[string]SpecialistAgentStatus, len(catalog.Profiles)),
	}
	for _, profile := range catalog.Profiles {
		supervisor.profiles[profile.ID] = profile
		supervisor.states[profile.ID] = SpecialistAgentStatus{
			AgentID: profile.ID,
			Lifecycle: profile.Lifecycle,
			EvidenceState: profile.EvidenceState,
			HealthState: "UNKNOWN",
			RecoveryRequired: false,
			Durability: "PROCESS_LOCAL_ONLY",
		}
	}
	return supervisor
}

func (s *SpecialistAgentSupervisor) Status(agentID string) (SpecialistAgentStatus, bool) {
	if s == nil { return SpecialistAgentStatus{}, false }
	s.mu.RLock()
	defer s.mu.RUnlock()
	status, ok := s.states[strings.TrimSpace(agentID)]
	return status, ok
}

func (s *SpecialistAgentSupervisor) Snapshot() []SpecialistAgentStatus {
	if s == nil { return nil }
	s.mu.RLock()
	defer s.mu.RUnlock()
	ids := make([]string, 0, len(s.states))
	for id := range s.states { ids = append(ids, id) }
	sort.Strings(ids)
	out := make([]SpecialistAgentStatus, 0, len(ids))
	for _, id := range ids { out = append(out, s.states[id]) }
	return out
}

func (s *SpecialistAgentSupervisor) ApplyAudit(rawResult, expectedCorrelationID string) (SpecialistAgentStatus, error) {
	if s == nil { return SpecialistAgentStatus{}, errors.New("SPECIALIST_SUPERVISOR_UNAVAILABLE") }
	var envelope struct {
		CorrelationID string `json:"correlation_id"`
		Audit struct {
			AgentID string `json:"agent_id"`
			Nucleus string `json:"nucleus"`
			CorrelationID string `json:"correlation_id"`
			State string `json:"state"`
			ReportHash string `json:"report_hash"`
			Findings []struct {
				Code string `json:"code"`
			} `json:"findings"`
		} `json:"audit"`
	}
	if err := json.Unmarshal([]byte(rawResult), &envelope); err != nil {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_RESULT_INVALID_JSON")
	}
	expectedCorrelationID = strings.TrimSpace(expectedCorrelationID)
	if expectedCorrelationID == "" || envelope.CorrelationID != expectedCorrelationID {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_CORRELATION_MISMATCH")
	}
	agentID := strings.TrimSpace(envelope.Audit.AgentID)
	if agentID == "" {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_AGENT_ID_MISSING")
	}
	state := strings.ToUpper(strings.TrimSpace(envelope.Audit.State))
	if state != "HEALTHY" && state != "DEGRADED" && state != "QUARANTINED" {
		return SpecialistAgentStatus{}, fmt.Errorf("SPECIALIST_SARA_AUDIT_STATE_INVALID: %s", state)
	}
	reportHash := strings.TrimSpace(envelope.Audit.ReportHash)
	if len(reportHash) != 64 {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_REPORT_HASH_INVALID")
	}
	if _, err := hex.DecodeString(reportHash); err != nil {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_REPORT_HASH_INVALID")
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	profile, exists := s.profiles[agentID]
	if !exists {
		return SpecialistAgentStatus{}, fmt.Errorf("SPECIALIST_SARA_AUDIT_AGENT_UNKNOWN: %s", agentID)
	}
	if !strings.EqualFold(strings.TrimSpace(envelope.Audit.Nucleus), profile.HostNucleus) {
		return SpecialistAgentStatus{}, fmt.Errorf("SPECIALIST_SARA_AUDIT_NUCLEUS_MISMATCH: %s", agentID)
	}
	if envelope.Audit.CorrelationID != expectedCorrelationID && state != "QUARANTINED" {
		return SpecialistAgentStatus{}, errors.New("SPECIALIST_SARA_AUDIT_CORRELATION_MISMATCH_WITHOUT_QUARANTINE")
	}
	current := s.states[agentID]
	if current.HealthState == "QUARANTINED" {
		// Quarantine is sticky. A HEALTHY or DEGRADED report cannot silently
		// reactivate a worker; a future human-approved recovery operation is required.
		current.RecoveryRequired = true
		current.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
		current.LastCorrelationID = expectedCorrelationID
		current.LastReportHash = reportHash
		s.states[agentID] = current
		return current, nil
	}
	current.AgentID = profile.ID
	current.Lifecycle = profile.Lifecycle
	current.EvidenceState = profile.EvidenceState
	current.HealthState = state
	current.LastCorrelationID = expectedCorrelationID
	current.LastReportHash = reportHash
	current.RecoveryRequired = state == "QUARANTINED"
	current.Durability = "PROCESS_LOCAL_ONLY"
	current.UpdatedAt = time.Now().UTC().Format(time.RFC3339Nano)
	current.FindingCodes = make([]string, 0, len(envelope.Audit.Findings))
	for _, finding := range envelope.Audit.Findings {
		if code := strings.TrimSpace(finding.Code); code != "" {
			current.FindingCodes = append(current.FindingCodes, code)
		}
	}
	s.states[agentID] = current
	return current, nil
}

type SpecialistPlanStep struct {
	TaskID             string   `json:"taskId"`
	AgentID            string   `json:"agentId"`
	AgentName          string   `json:"agentName"`
	HostNucleus        string   `json:"hostNucleus"`
	DependsOn          []string `json:"dependsOn,omitempty"`
	Functions          []string `json:"functions"`
	SystemPromptRef    string   `json:"systemPromptRef"`
	InputRef           string   `json:"inputRef,omitempty"`
	AcceptanceCriteria []string `json:"acceptanceCriteria,omitempty"`
	WorkerLifecycle    string   `json:"workerLifecycle"`
	EvidenceState      string   `json:"evidenceState"`
	HealthState        string   `json:"healthState"`
	Executable         bool     `json:"executable"`
}

type SpecialistPlan struct {
	Schema              string               `json:"schema"`
	Version             string               `json:"version"`
	PlanID              string               `json:"planId"`
	CorrelationID       string               `json:"correlationId"`
	Objective           string               `json:"objective"`
	Status              string               `json:"status"`
	ExecutionState      string               `json:"executionState"`
	EvidenceState       string               `json:"evidenceState"`
	ExecutionEligible   bool                 `json:"executionEligible"`
	ExecutionBlocker    string               `json:"executionBlocker"`
	MaxParallel         int                  `json:"maxParallel"`
	ParallelGroups      [][]string           `json:"parallelGroups"`
	OrderedTasks        []SpecialistPlanStep `json:"orderedTasks"`
	Coordinator         SpecialistCoordinator `json:"coordinator"`
	Communication       map[string]any       `json:"communication"`
	MemoryPolicy        map[string]any       `json:"memoryPolicy"`
}

func loadSpecialistCatalog() (SpecialistCatalog, string, error) {
	candidates := []string{}
	if configured := strings.TrimSpace(os.Getenv("SOUL_SPECIALIST_AGENT_CATALOG")); configured != "" {
		candidates = append(candidates, configured)
	}
	candidates = append(candidates,
		"integrations/specialist-agent-profiles.json",
		filepath.Join("..", "integrations", "specialist-agent-profiles.json"),
		"/app/integrations/specialist-agent-profiles.json",
	)

	var lastErr error
	seen := map[string]struct{}{}
	for _, candidate := range candidates {
		clean := filepath.Clean(candidate)
		if _, exists := seen[clean]; exists {
			continue
		}
		seen[clean] = struct{}{}
		raw, err := os.ReadFile(clean)
		if err != nil {
			lastErr = err
			continue
		}
		var catalog SpecialistCatalog
		if err := json.Unmarshal(raw, &catalog); err != nil {
			return SpecialistCatalog{}, clean, fmt.Errorf("SPECIALIST_CATALOG_INVALID_JSON: %w", err)
		}
		if err := validateSpecialistCatalog(catalog, clean); err != nil {
			return SpecialistCatalog{}, clean, err
		}
		return catalog, clean, nil
	}
	if lastErr == nil {
		lastErr = errors.New("catalog file not found")
	}
	return SpecialistCatalog{}, "", fmt.Errorf("SPECIALIST_CATALOG_NOT_AVAILABLE: %w", lastErr)
}

func validateSpecialistCatalog(catalog SpecialistCatalog, catalogPath string) error {
	if catalog.Schema != SpecialistCatalogSchema || catalog.Version != "1.0.0" || catalog.System != "SOUL/Aeternum" {
		return errors.New("SPECIALIST_CATALOG_IDENTITY_MISMATCH")
	}
	if catalog.Coordinator.ID != "n07.orchestrator" ||
		catalog.Coordinator.Nucleus != "N07" ||
		catalog.Coordinator.Authority != "federation-control-plane" ||
		catalog.Coordinator.CreatesNewWorker {
		return errors.New("SPECIALIST_COORDINATOR_AUTHORITY_MISMATCH")
	}
	if catalog.PromptBaseRef != "integrations/specialist-agent-prompts/BASELINE.md" {
		return errors.New("SPECIALIST_BASE_PROMPT_REFERENCE_INVALID")
	}
	catalogRoot := filepath.Dir(filepath.Dir(catalogPath))
	basePromptPath := filepath.Join(catalogRoot, filepath.FromSlash(catalog.PromptBaseRef))
	basePrompt, err := os.ReadFile(basePromptPath)
	if err != nil {
		return fmt.Errorf("SPECIALIST_BASE_PROMPT_UNAVAILABLE: %w", err)
	}
	for _, section := range []string{
		"## Identidade e honestidade",
		"## Regras de evidência",
		"## Pesquisa e método",
		"## Permissões e segurança",
		"## Colaboração",
		"## Contrato mínimo de saída",
	} {
		if !strings.Contains(string(basePrompt), section) {
			return fmt.Errorf("SPECIALIST_BASE_PROMPT_SECTION_MISSING: %s", section)
		}
	}
	if len(catalog.Profiles) != 10 {
		return fmt.Errorf("SPECIALIST_PROFILE_COUNT_INVALID: expected 10, got %d", len(catalog.Profiles))
	}
	seen := map[string]struct{}{}
	allowedNuclei := map[string]bool{
		"N01": true, "N02": true, "N03": true, "N04": true,
		"N05": true, "N06": true, "N07": true, "SARA": true,
	}
	for _, profile := range catalog.Profiles {
		if strings.TrimSpace(profile.ID) == "" || strings.TrimSpace(profile.Name) == "" {
			return errors.New("SPECIALIST_PROFILE_IDENTITY_REQUIRED")
		}
		if _, exists := seen[profile.ID]; exists {
			return fmt.Errorf("SPECIALIST_PROFILE_DUPLICATE: %s", profile.ID)
		}
		seen[profile.ID] = struct{}{}
		if !allowedNuclei[profile.HostNucleus] || profile.AuthorityMode != "support-worker" {
			return fmt.Errorf("SPECIALIST_PROFILE_OWNERSHIP_INVALID: %s", profile.ID)
		}
		if profile.Lifecycle != "DESIGNED" || profile.EvidenceState != "PROJECTED" {
			return fmt.Errorf("SPECIALIST_PROFILE_UNVERIFIED_STATE_INVALID: %s", profile.ID)
		}
		if profile.AcademicStandard.Target != "masters-and-doctoral-equivalent" ||
			profile.AcademicStandard.CredentialClaim ||
			profile.AcademicStandard.Validation != "competency-tests-and-evidence" {
			return fmt.Errorf("SPECIALIST_PROFILE_ACADEMIC_STANDARD_INVALID: %s", profile.ID)
		}
		if len(profile.Functions) < 2 {
			return fmt.Errorf("SPECIALIST_PROFILE_FUNCTIONS_INCOMPLETE: %s", profile.ID)
		}
		promptRef := strings.TrimSpace(profile.SystemPromptRef)
		if !strings.HasPrefix(promptRef, "integrations/specialist-agent-prompts/SOUL.") ||
			!strings.HasSuffix(promptRef, ".md") || strings.Contains(promptRef, "..") {
			return fmt.Errorf("SPECIALIST_PROFILE_PROMPT_REFERENCE_INVALID: %s", profile.ID)
		}
		promptPath := filepath.Join(catalogRoot, filepath.FromSlash(promptRef))
		promptBytes, err := os.ReadFile(promptPath)
		if err != nil {
			return fmt.Errorf("SPECIALIST_PROFILE_PROMPT_UNAVAILABLE: %s: %w", profile.ID, err)
		}
		for _, section := range []string{
			"# " + profile.ID + " —",
			"## Missão",
			"## Funções centrais",
			"## Método obrigatório",
			"## Rubrica de excelência",
			"## Limites",
		} {
			if !strings.Contains(string(promptBytes), section) {
				return fmt.Errorf("SPECIALIST_PROFILE_PROMPT_SECTION_MISSING: %s: %s", profile.ID, section)
			}
		}
		if len(profile.AllowedTools) != 0 || profile.ResourceLimits.MaxToolCalls != 0 {
			return fmt.Errorf("SPECIALIST_PROFILE_TOOLS_MUST_REMAIN_CLOSED: %s", profile.ID)
		}
	}
	return nil
}

func RegisterSpecialistAgentOperations(e *Engine, modelPeers ...GeminiPeerCaller) error {
	if e == nil {
		return errors.New("orchestrator engine is required")
	}
	catalog, catalogPath, err := loadSpecialistCatalog()
	if err != nil {
		return err
	}
	supervisor := NewSpecialistAgentSupervisor(catalog)
	var modelPeer GeminiPeerCaller
	if len(modelPeers) > 0 {
		modelPeer = modelPeers[0]
	}

	if err := e.Register(SpecialistDescribeOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil {
			return specialistOperationFail(message, err)
		}
		raw, err := json.Marshal(map[string]any{
			"catalog": catalog,
			"catalogPath": catalogPath,
			"coordinatorAuthority": "N07",
			"runtimeState": "DESIGNED_ONLY",
			"executionClaim": false,
			"note": "The ten profiles are declared specialist designs, not active worker processes.",
		})
		if err != nil {
			return specialistOperationFail(message, err)
		}
		return protocol.Result{
			TraceID: message.TraceID, CorrelationID: message.CorrelationID,
			Source: "N07.specialists", Target: message.Source, Status: "ok",
			Metadata: map[string]string{"catalog_json": string(raw)},
		}, nil
	}); err != nil {
		return err
	}

	if err := e.Register(SpecialistApplyAuditOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil { return specialistOperationFail(message, err) }
		raw := strings.TrimSpace(message.Metadata["sara_result_json"])
		if raw == "" { return specialistOperationFail(message, errors.New("SPECIALIST_SARA_AUDIT_RESULT_REQUIRED")) }
		status, err := supervisor.ApplyAudit(raw, message.CorrelationID)
		if err != nil { return specialistOperationFail(message, err) }
		encoded, err := json.Marshal(status)
		if err != nil { return specialistOperationFail(message, err) }
		return protocol.Result{
			TraceID: message.TraceID, CorrelationID: message.CorrelationID,
			Source: "N07.specialist-supervisor", Target: message.Source, Status: "ok",
			Metadata: map[string]string{"specialist_status_json": string(encoded)},
		}, nil
	}); err != nil { return err }

	if err := e.Register(SpecialistStatusOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil { return specialistOperationFail(message, err) }
		encoded, err := json.Marshal(map[string]any{
			"durability": "PROCESS_LOCAL_ONLY",
			"statuses": supervisor.Snapshot(),
			"note": "Supervisor state is process-local; durable recovery gating is a later deployment gate.",
		})
		if err != nil { return specialistOperationFail(message, err) }
		return protocol.Result{
			TraceID: message.TraceID, CorrelationID: message.CorrelationID,
			Source: "N07.specialist-supervisor", Target: message.Source, Status: "ok",
			Metadata: map[string]string{"specialist_statuses_json": string(encoded)},
		}, nil
	}); err != nil { return err }

	if err := e.Register(SpecialistPlanOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil {
			return specialistOperationFail(message, err)
		}
		objective := strings.TrimSpace(message.Metadata["objective"])
		if objective == "" {
			return specialistOperationFail(message, errors.New("SPECIALIST_OBJECTIVE_REQUIRED"))
		}
		correlationID := strings.TrimSpace(message.CorrelationID)
		if correlationID == "" {
			return specialistOperationFail(message, errors.New("SPECIALIST_CORRELATION_REQUIRED"))
		}
		rawTasks := strings.TrimSpace(message.Metadata["tasks_json"])
		if rawTasks == "" {
			return specialistOperationFail(message, errors.New("SPECIALIST_TASKS_REQUIRED"))
		}
		var tasks []SpecialistTask
		if err := json.Unmarshal([]byte(rawTasks), &tasks); err != nil {
			return specialistOperationFail(message, errors.New("SPECIALIST_TASKS_INVALID_JSON"))
		}
		maxParallel := 4
		if requested := strings.TrimSpace(message.Metadata["max_parallel"]); requested != "" {
			var parsed int
			if _, err := fmt.Sscanf(requested, "%d", &parsed); err != nil {
				return specialistOperationFail(message, errors.New("SPECIALIST_MAX_PARALLEL_INVALID"))
			}
			if parsed < 1 {
				return specialistOperationFail(message, errors.New("SPECIALIST_MAX_PARALLEL_MUST_BE_POSITIVE"))
			}
			if parsed > 10 {
				parsed = 10
			}
			maxParallel = parsed
		}
		for _, task := range tasks {
			status, exists := supervisor.Status(task.AgentID)
			if !exists { return specialistOperationFail(message, fmt.Errorf("SPECIALIST_AGENT_UNKNOWN: %s", task.AgentID)) }
			if status.HealthState == "QUARANTINED" || status.Lifecycle == "STOPPED" {
				return specialistOperationFail(message, fmt.Errorf("SPECIALIST_AGENT_NOT_ELIGIBLE: %s is %s", task.AgentID, status.HealthState))
			}
		}
		plan, err := buildSpecialistPlan(catalog, tasks, objective, correlationID, message.TraceID, maxParallel)
		if err != nil {
			return specialistOperationFail(message, err)
		}
		for i := range plan.OrderedTasks {
			status, _ := supervisor.Status(plan.OrderedTasks[i].AgentID)
			plan.OrderedTasks[i].HealthState = status.HealthState
		}
		raw, err := json.Marshal(plan)
		if err != nil {
			return specialistOperationFail(message, err)
		}
		return protocol.Result{
			TraceID: message.TraceID, CorrelationID: correlationID,
			Source: "N07.specialists", Target: message.Source, Status: "ok",
			Metadata: map[string]string{"plan_json": string(raw)},
		}, nil
	}); err != nil {
		return err
	}

	if err := e.Register(SpecialistExecuteOperation, func(ctx context.Context, message protocol.Message) (protocol.Result, error) {
		if err := ctx.Err(); err != nil {
			return specialistOperationFail(message, err)
		}
		if !evBool(os.Getenv("SOUL_SPECIALIST_EXECUTION_ENABLED")) {
			return specialistOperationFail(message, errors.New("SPECIALIST_EXECUTION_DISABLED"))
		}
		if modelPeer == nil {
			return specialistOperationFail(message, errors.New("SPECIALIST_MODEL_PEER_UNAVAILABLE"))
		}
		if strings.TrimSpace(message.CorrelationID) == "" {
			return specialistOperationFail(message, errors.New("SPECIALIST_CORRELATION_REQUIRED"))
		}
		agentID := strings.TrimSpace(message.Metadata["agent_id"])
		profile, exists := findSpecialistProfile(catalog, agentID)
		if !exists {
			return specialistOperationFail(message, fmt.Errorf("SPECIALIST_AGENT_UNKNOWN: %s", agentID))
		}
		status, exists := supervisor.Status(agentID)
		if !exists || status.HealthState == "QUARANTINED" || status.RecoveryRequired {
			return specialistOperationFail(message, errors.New("SPECIALIST_AGENT_QUARANTINED_OR_RECOVERY_REQUIRED"))
		}
		if len(profile.AllowedTools) != 0 || profile.ResourceLimits.MaxToolCalls != 0 {
			return specialistOperationFail(message, errors.New("SPECIALIST_AGENT_TOOL_POLICY_NOT_CLOSED"))
		}

		task := strings.TrimSpace(message.Metadata["task"])
		if task == "" || len(task) > 16000 {
			return specialistOperationFail(message, errors.New("SPECIALIST_TASK_TEXT_OUT_OF_RANGE"))
		}
		contextText := strings.TrimSpace(message.Metadata["context"])
		if len(contextText) > 16000 {
			return specialistOperationFail(message, errors.New("SPECIALIST_CONTEXT_OUT_OF_RANGE"))
		}
		acceptance := strings.TrimSpace(message.Metadata["acceptance_criteria"])
		if len(acceptance) > 8000 {
			return specialistOperationFail(message, errors.New("SPECIALIST_ACCEPTANCE_CRITERIA_OUT_OF_RANGE"))
		}

		catalogRoot := filepath.Dir(filepath.Dir(catalogPath))
		basePrompt, err := os.ReadFile(filepath.Join(catalogRoot, filepath.FromSlash(catalog.PromptBaseRef)))
		if err != nil {
			return specialistOperationFail(message, fmt.Errorf("SPECIALIST_BASE_PROMPT_UNAVAILABLE: %w", err))
		}
		specialistPrompt, err := os.ReadFile(filepath.Join(catalogRoot, filepath.FromSlash(profile.SystemPromptRef)))
		if err != nil {
			return specialistOperationFail(message, fmt.Errorf("SPECIALIST_PROFILE_PROMPT_UNAVAILABLE: %w", err))
		}
		additionalInstruction := strings.TrimSpace(string(basePrompt)) + "\n\n" + strings.TrimSpace(string(specialistPrompt))
		if len(additionalInstruction) > 40000 {
			return specialistOperationFail(message, errors.New("SPECIALIST_COMPOSED_PROMPT_TOO_LARGE"))
		}
		userInput := "TAREFA:\n" + task
		if contextText != "" {
			userInput += "\n\nCONTEXTO FORNECIDO:\n" + contextText
		}
		if acceptance != "" {
			userInput += "\n\nCRITÉRIOS DE ACEITE:\n" + acceptance
		}

		timeout := time.Duration(profile.ResourceLimits.MaxDurationMS) * time.Millisecond
		if timeout <= 0 || timeout > 120*time.Second {
			timeout = 90 * time.Second
		}
		execCtx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		upstream, callErr := modelPeer.CallWithCorrelation(execCtx, "N02", "inference.specialist.generate", map[string]any{
			"specialistAgentId": agentID,
			"text": userInput,
			"additionalSystemInstruction": additionalInstruction,
		}, message.CorrelationID)
		if callErr != nil {
			return specialistOperationFail(message, fmt.Errorf("SPECIALIST_MODEL_CALL_FAILED: %w", callErr))
		}
		response := responsePayload(upstream)
		outputText, _ := response["text"].(string)
		if strings.TrimSpace(outputText) == "" {
			outputText, _ = response["output_text"].(string)
		}
		if strings.TrimSpace(outputText) == "" {
			return specialistOperationFail(message, errors.New("SPECIALIST_MODEL_RESPONSE_EMPTY"))
		}
		resultJSON, err := json.Marshal(map[string]any{
			"agentId": agentID,
			"agentName": profile.Name,
			"hostNucleus": profile.HostNucleus,
			"provider": "N02",
			"capability": "inference.specialist.generate",
			"correlationId": message.CorrelationID,
			"executionState": "EXECUTED",
			"evidenceState": "UNMEASURABLE",
			"agentLifecycle": profile.Lifecycle,
			"nativeToolsEnabled": false,
			"nativeToolCalls": 0,
			"auditRequired": true,
			"outputText": outputText,
			"note": "A real N02 model response was received. Trusted runtime attestation and SARA audit are still required before any REAL health or lifecycle promotion.",
		})
		if err != nil {
			return specialistOperationFail(message, err)
		}
		return protocol.Result{
			TraceID: message.TraceID,
			CorrelationID: message.CorrelationID,
			Source: "N07.specialists",
			Target: message.Source,
			Status: "ok",
			Metadata: map[string]string{"execution_json": string(resultJSON)},
		}, nil
	}); err != nil {
		return err
	}
	return nil
}

func findSpecialistProfile(catalog SpecialistCatalog, agentID string) (SpecialistProfile, bool) {
	for _, profile := range catalog.Profiles {
		if profile.ID == agentID {
			return profile, true
		}
	}
	return SpecialistProfile{}, false
}

func buildSpecialistPlan(catalog SpecialistCatalog, tasks []SpecialistTask, objective, correlationID, planID string, maxParallel int) (SpecialistPlan, error) {
	if len(tasks) == 0 || len(tasks) > 64 {
		return SpecialistPlan{}, errors.New("SPECIALIST_TASK_COUNT_OUT_OF_RANGE")
	}
	if maxParallel < 1 {
		return SpecialistPlan{}, errors.New("SPECIALIST_MAX_PARALLEL_MUST_BE_POSITIVE")
	}
	profiles := make(map[string]SpecialistProfile, len(catalog.Profiles))
	for _, profile := range catalog.Profiles {
		profiles[profile.ID] = profile
	}

	taskByID := make(map[string]SpecialistTask, len(tasks))
	indegree := make(map[string]int, len(tasks))
	dependents := make(map[string][]string, len(tasks))
	level := make(map[string]int, len(tasks))
	for _, task := range tasks {
		task.TaskID = strings.TrimSpace(task.TaskID)
		task.AgentID = strings.TrimSpace(task.AgentID)
		if task.TaskID == "" || task.AgentID == "" {
			return SpecialistPlan{}, errors.New("SPECIALIST_TASK_ID_AND_AGENT_REQUIRED")
		}
		if _, exists := taskByID[task.TaskID]; exists {
			return SpecialistPlan{}, fmt.Errorf("SPECIALIST_TASK_DUPLICATE: %s", task.TaskID)
		}
		if _, exists := profiles[task.AgentID]; !exists {
			return SpecialistPlan{}, fmt.Errorf("SPECIALIST_AGENT_UNKNOWN: %s", task.AgentID)
		}
		if len(task.DependsOn) > 64 {
			return SpecialistPlan{}, fmt.Errorf("SPECIALIST_DEPENDENCY_LIMIT_EXCEEDED: %s", task.TaskID)
		}
		taskByID[task.TaskID] = task
		indegree[task.TaskID] = len(task.DependsOn)
	}

	for _, task := range tasks {
		seenDeps := map[string]struct{}{}
		for _, dependency := range task.DependsOn {
			dependency = strings.TrimSpace(dependency)
			if dependency == "" || dependency == task.TaskID {
				return SpecialistPlan{}, fmt.Errorf("SPECIALIST_DEPENDENCY_INVALID: %s", task.TaskID)
			}
			if _, exists := taskByID[dependency]; !exists {
				return SpecialistPlan{}, fmt.Errorf("SPECIALIST_DEPENDENCY_NOT_FOUND: %s -> %s", task.TaskID, dependency)
			}
			if _, duplicate := seenDeps[dependency]; duplicate {
				return SpecialistPlan{}, fmt.Errorf("SPECIALIST_DEPENDENCY_DUPLICATE: %s -> %s", task.TaskID, dependency)
			}
			seenDeps[dependency] = struct{}{}
			dependents[dependency] = append(dependents[dependency], task.TaskID)
		}
	}

	ready := make([]string, 0, len(tasks))
	for taskID, degree := range indegree {
		if degree == 0 {
			ready = append(ready, taskID)
		}
	}
	sort.Strings(ready)
	orderedIDs := make([]string, 0, len(tasks))
	for len(ready) > 0 {
		current := ready[0]
		ready = ready[1:]
		orderedIDs = append(orderedIDs, current)
		for _, child := range dependents[current] {
			if level[child] < level[current]+1 {
				level[child] = level[current] + 1
			}
			indegree[child]--
			if indegree[child] == 0 {
				ready = append(ready, child)
				sort.Strings(ready)
			}
		}
	}
	if len(orderedIDs) != len(tasks) {
		return SpecialistPlan{}, errors.New("SPECIALIST_DEPENDENCY_CYCLE_DETECTED")
	}

	byLevel := map[int][]SpecialistTask{}
	levels := make([]int, 0)
	levelSeen := map[int]struct{}{}
	for _, taskID := range orderedIDs {
		currentLevel := level[taskID]
		if _, exists := levelSeen[currentLevel]; !exists {
			levelSeen[currentLevel] = struct{}{}
			levels = append(levels, currentLevel)
		}
		byLevel[currentLevel] = append(byLevel[currentLevel], taskByID[taskID])
	}
	sort.Ints(levels)

	plan := SpecialistPlan{
		Schema: SpecialistPlanSchema,
		Version: "1.0.0",
		PlanID: planID,
		CorrelationID: correlationID,
		Objective: objective,
		Status: "PLANNED",
		ExecutionState: "NOT_EXECUTED",
		EvidenceState: "PROJECTED",
		ExecutionEligible: false,
		ExecutionBlocker: "SPECIALIST_RUNTIME_NOT_BOUND; tool allowlists are empty; no specialist execution is claimed",
		MaxParallel: maxParallel,
		ParallelGroups: [][]string{},
		OrderedTasks: []SpecialistPlanStep{},
		Coordinator: catalog.Coordinator,
		Communication: map[string]any{
			"protocol": "soul-mesh/1",
			"contractVersion": "1.1.0",
			"correlationId": correlationID,
			"newMessageIdPerHop": true,
			"transportOwner": "N07",
			"secondaryBus": false,
		},
		MemoryPolicy: map[string]any{
			"taskContext": "task-scoped",
			"persistentWrite": "proposal-only",
			"validationRequired": true,
			"memoryOwner": "SARA",
			"retrievalConsumer": "N05",
		},
	}

	for _, currentLevel := range levels {
		items := byLevel[currentLevel]
		sort.Slice(items, func(i, j int) bool { return items[i].TaskID < items[j].TaskID })
		wave := make([]string, 0, maxParallel)
		agentsInWave := map[string]struct{}{}
		flush := func() {
			if len(wave) > 0 {
				plan.ParallelGroups = append(plan.ParallelGroups, append([]string(nil), wave...))
				wave = wave[:0]
				agentsInWave = map[string]struct{}{}
			}
		}
		for _, task := range items {
			profile := profiles[task.AgentID]
			if profile.ResourceLimits.Concurrency > 0 && len(wave) >= maxParallel {
				flush()
			}
			if _, sameAgent := agentsInWave[task.AgentID]; sameAgent {
				flush()
			}
			agentsInWave[task.AgentID] = struct{}{}
			wave = append(wave, task.TaskID)
			plan.OrderedTasks = append(plan.OrderedTasks, SpecialistPlanStep{
				TaskID: task.TaskID,
				AgentID: profile.ID,
				AgentName: profile.Name,
				HostNucleus: profile.HostNucleus,
				DependsOn: append([]string(nil), task.DependsOn...),
				Functions: append([]string(nil), profile.Functions...),
				SystemPromptRef: profile.SystemPromptRef,
				InputRef: task.InputRef,
				AcceptanceCriteria: append([]string(nil), task.AcceptanceCriteria...),
				WorkerLifecycle: profile.Lifecycle,
				EvidenceState: profile.EvidenceState,
				HealthState: "UNKNOWN",
				Executable: false,
			})
		}
		flush()
	}
	return plan, nil
}

func specialistOperationFail(message protocol.Message, err error) (protocol.Result, error) {
	return protocol.Result{
		TraceID: message.TraceID,
		CorrelationID: message.CorrelationID,
		Source: "N07.specialists",
		Target: message.Source,
		Status: "error",
		Error: err.Error(),
	}, err
}
