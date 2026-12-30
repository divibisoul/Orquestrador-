package learning

// LearningCaseObservation is scoped to one process-local supervised identity.
// It describes actual measured deltas, not a proof of restart durability.
type LearningCaseMeasure struct {
	Steps       uint64  `json:"steps"`
	Experiences uint64  `json:"experiences"`
	Supervised  uint64  `json:"supervised"`
	Attempts    uint64  `json:"attempts"`
	Weight      float64 `json:"weight"`
}
type LearningCaseObservation struct {
	CycleID         string              `json:"cycle_id"`
	CorrelationID   string              `json:"correlation_id"`
	EffectHash      string              `json:"effect_hash"`
	AppliedBefore   LearningCaseMeasure `json:"applied_before"`
	AppliedAfter    LearningCaseMeasure `json:"applied_after"`
	ReplayBefore    LearningCaseMeasure `json:"replay_before"`
	ReplayAfter     LearningCaseMeasure `json:"replay_after"`
	StoreConfigured bool                `json:"store_configured"`
}
type LearningCaseObserver func(LearningCaseObservation)

func (m *Machine) SetLearningCaseObserver(o LearningCaseObserver) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.caseObserver = o
}
func (m *Machine) learningCaseObserver() LearningCaseObserver {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.caseObserver
}
func (m *Machine) caseMeasure(e Experience) LearningCaseMeasure {
	steps, _ := m.neural.Health()["learning_steps"].(uint64)
	m.mu.RLock()
	r, ok := m.routes[routeKey(e.Source, e.Target, e.Capability)]
	m.mu.RUnlock()
	if !ok {
		r.Weight = .5
	}
	return LearningCaseMeasure{steps, m.experiences.Load(), m.supervised.Load(), r.Attempts, r.Weight}
}
func (g *sandhiGuard) rememberCase(e Experience, v LearningCaseObservation) {
	g.mu.Lock()
	defer g.mu.Unlock()
	k := sandhiKey{e.Source, e.Target, e.Capability, e.ID, e.EventType}
	r, ok := g.entries[k]
	if ok && r.state == "pending" {
		r.proof = &v
		g.entries[k] = r
	}
}
func (g *sandhiGuard) takeCase(e Experience, before, after LearningCaseMeasure) *LearningCaseObservation {
	g.mu.Lock()
	defer g.mu.Unlock()
	k := sandhiKey{e.Source, e.Target, e.Capability, e.ID, e.EventType}
	r, ok := g.entries[k]
	if !ok || r.state != "applied" || r.proof == nil {
		return nil
	}
	proof := *r.proof
	// One attempt only, including ambiguity; no historic effect is retried.
	r.proof = nil
	g.entries[k] = r
	if before != after || before != proof.AppliedAfter {
		return nil
	}
	proof.ReplayBefore = before
	proof.ReplayAfter = after
	return &proof
}
func validCaseDelta(b, a LearningCaseMeasure) bool {
	return a.Steps == b.Steps+1 && a.Experiences == b.Experiences+1 && a.Supervised == b.Supervised+1 && a.Attempts == b.Attempts+1
}
func emitCase(observer LearningCaseObserver, c LearningCaseObservation) {
	defer func() { _ = recover() }()
	observer(c)
}
