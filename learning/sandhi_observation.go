package learning

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

// SandhiObservation contains only bounded digests and source-local measurements.
// It cannot attest external transport, canonical promotion or durable SARA state.
type SandhiObservation struct {
	CycleID           string
	CorrelationID     string
	Operation         string
	InputHash         string
	ValidationHash    string
	EffectHash        string
	InputCount        int
	TargetCount       int
	RouteAttempts     uint64
	RouteWeight       float64
	StoreConfigured   bool
	TrainingActionSHA string
	TrainingReviewSHA string
}
type SandhiObserver func(SandhiObservation)

// SetSandhiObserver selects the optional observation sink; it never adds a learner.
// The sink is called after successful mutation and persistence (if configured).
func (m *Machine) SetSandhiObserver(observer SandhiObserver) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.sandhiObserver = observer
}
func (m *Machine) observer() SandhiObserver {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.sandhiObserver
}
func sandhiDigest(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func prepareSandhi(exp Experience, operation string) SandhiObservation {
	exp.Timestamp = time.Time{}
	o := SandhiObservation{
		CycleID:       sandhiDigest([]string{"N07", operation, exp.Source, exp.Target, exp.Capability, exp.ID, exp.CorrelationID}),
		CorrelationID: exp.CorrelationID, Operation: operation,

		InputHash: sandhiDigest([]any{"INPUT_RECEIVED", exp}), InputCount: len(exp.Input), TargetCount: len(exp.TargetVector),
	}
	if exp.Source == "N06" && operation == "neural.learn@1.0.0" {
		o.TrainingActionSHA = exp.Metadata["training_action_sha256"]
		o.TrainingReviewSHA = exp.Metadata["training_sara_review_sha256"]
	}
	o.ValidationHash = sandhiDigest([]any{"VALIDATED_AND_ROUTED", o.InputHash, exp.Source, exp.Target, exp.Capability, exp.EventType, "prefrontal-admitted", "replay-reserved"})
	return o
}

// No sink panic or transport result changes the already-completed native effect.
func finishSandhi(observer SandhiObserver, o SandhiObservation, route RouteState, store bool) {
	if observer == nil || o.InputHash == "" || o.ValidationHash == "" {
		return
	}
	defer func() { _ = recover() }()
	o.RouteAttempts = route.Attempts
	o.RouteWeight = route.Weight
	o.StoreConfigured = store
	o.EffectHash = sandhiDigest([]any{"EFFECT_APPLIED", o.ValidationHash, route, store, "cortex-observed", "native-counters-incremented"})
	if o.EffectHash != "" {
		observer(o)
	}
}
