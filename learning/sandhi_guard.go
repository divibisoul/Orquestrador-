package learning

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"sync"
	"time"
)

// Sandhi stops a repeated or conflicting experience before another mutation.
// A process-local replay guard is not a durable transaction or proof of a
// storage outcome. An ambiguous effect stays quarantined until restart.
var (
	ErrLearningAlreadyApplied   = errors.New("LEARNING_ALREADY_APPLIED_NO_EFFECT")
	ErrLearningIdentityConflict = errors.New("LEARNING_IDENTITY_CONFLICT")
	ErrLearningUnconfirmed      = errors.New("LEARNING_EFFECT_UNCONFIRMED")
	ErrLearningInFlight         = errors.New("LEARNING_EFFECT_IN_FLIGHT")
	ErrLearningRejected         = errors.New("LEARNING_PREVIOUSLY_REJECTED")
	ErrLearningCapacity         = errors.New("LEARNING_SANDHI_CAPACITY")
)

const sandhiReplayWindow = 120 * time.Second
const sandhiCapacity = 4096

type sandhiKey struct {
	Source, Target, Capability, ID string
	Kind                           EventType
}
type sandhiEntry struct {
	hash     [32]byte
	state    string
	finished time.Time
}
type sandhiGuard struct {
	mu      sync.Mutex
	entries map[sandhiKey]sandhiEntry
	now     func() time.Time
}

func newSandhiGuard() *sandhiGuard {
	return &sandhiGuard{entries: make(map[sandhiKey]sandhiEntry), now: time.Now}
}
func (g *sandhiGuard) reserve(exp Experience) (func(string), error) {
	// Timestamp is observation time and may be generated again at ingress.
	// All effect-bearing fields, including provenance and metadata, remain bound.
	exp.Timestamp = time.Time{}
	b, e := json.Marshal(exp)
	if e != nil {
		return nil, e
	}
	hash := sha256.Sum256(b)
	key := sandhiKey{exp.Source, exp.Target, exp.Capability, exp.ID, exp.EventType}
	g.mu.Lock()
	defer g.mu.Unlock()
	now := g.now()
	for k, v := range g.entries {
		if (v.state == "applied" || v.state == "rejected") && now.Sub(v.finished) >= sandhiReplayWindow {
			delete(g.entries, k)
		}
	}
	if v, ok := g.entries[key]; ok {
		if hash != v.hash {
			return nil, ErrLearningIdentityConflict
		}
		switch v.state {
		case "applied":
			return nil, ErrLearningAlreadyApplied
		case "pending":
			return nil, ErrLearningInFlight
		case "rejected":
			return nil, ErrLearningRejected
		default:
			return nil, ErrLearningUnconfirmed
		}
	}
	if len(g.entries) >= sandhiCapacity {
		return nil, ErrLearningCapacity
	}
	g.entries[key] = sandhiEntry{hash: hash, state: "pending"}
	return func(state string) {
		g.mu.Lock()
		defer g.mu.Unlock()
		v := g.entries[key]
		v.state = state
		v.finished = g.now()
		g.entries[key] = v
	}, nil
}
