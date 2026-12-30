// Native N07 source: distinct observation subscriber and bounded control queue.
// Transport remains the existing Mesh peer client; this package does not claim scheduler/GPU control.
package circulation

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"math"
	"sort"
	"sync"
	"time"
)

var domains = map[string]bool{"N01": true, "N02": true, "N03": true, "N04": true, "N05": true, "N06": true, "N07": true, "SARA": true, "CCRO": true, "JEV": true}

func SignOrigin(origin, target, cap, corr string, p map[string]any, key string) (map[string]any, error) {
	if !domains[origin] || !domains[target] || origin == target || origin == "N01" || !goodID(corr) || len(key) < 32 || (cap != Event && cap != Control) || p["origin"] != origin || p["target"] != target {
		return nil, errc("CIRCULATION_IDENTITY")
	}
	raw, e := json.Marshal(p)
	if e != nil || len(raw) > 8192 {
		return nil, errc("CIRCULATION_PAYLOAD_BOUND")
	}
	b := base64.StdEncoding.EncodeToString(raw)
	return map[string]any{"origin": origin, "target": target, "body_b64": b, "originProof": originProof(key, origin, target, "", cap, corr, b)}, nil
}
func VerifyOwnerReceipt(origin, target, cap, corr string, outer map[string]any, key string) (map[string]any, error) {
	if !domains[origin] || !domains[target] || origin == target || origin == "N01" || !goodID(corr) || len(key) < 32 || (cap != Event && cap != Control) || !exact(outer, "receipt_b64", "consumerProof") {
		return nil, errc("CIRCULATION_RECEIPT_INVALID")
	}
	b, ok := outer["receipt_b64"].(string)
	sig, sok := outer["consumerProof"].(string)
	if !ok || !sok || len(b) > 10924 || !hmac.Equal([]byte(originProof(key, origin, target, "/receipt", cap, corr, b)), []byte(sig)) {
		return nil, errc("CIRCULATION_RECEIPT_AUTH_INVALID")
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(b)
	if e != nil || len(raw) > 8192 || base64.StdEncoding.EncodeToString(raw) != b {
		return nil, errc("CIRCULATION_RECEIPT_INVALID")
	}
	var r map[string]any
	if json.Unmarshal(raw, &r) != nil || r == nil || r["origin"] != origin || !(r["target"] == target || r["consumer"] == target) || !(r["correlationId"] == corr || r["causationId"] == corr) {
		return nil, errc("CIRCULATION_RECEIPT_IDENTITY")
	}
	return r, nil
}

type Dispatch func(context.Context, string, map[string]any) (map[string]any, error)
type sourceWork struct {
	ctx      context.Context
	cap      string
	payload  map[string]any
	priority float64
	created  time.Time
	result   chan result
}
type Source struct {
	dispatch  Dispatch
	events    chan sourceWork
	mu        sync.Mutex
	controls  []sourceWork
	wake      chan struct{}
	stop      chan struct{}
	closeOnce sync.Once
}

func NewSource(dispatch Dispatch) *Source {
	s := &Source{dispatch: dispatch, events: make(chan sourceWork, 32), wake: make(chan struct{}, 3), stop: make(chan struct{})}
	go s.eventWorker()
	for i := 0; i < 3; i++ {
		go s.controlWorker()
	}
	return s
}
func (s *Source) Close() { s.closeOnce.Do(func() { close(s.stop) }) }
func newSourceID() (string, error) {
	b := make([]byte, 16)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	return hex.EncodeToString(b), nil
}
func (s *Source) execute(w sourceWork) {
	if w.ctx.Err() != nil || time.Since(w.created) > 30*time.Second {
		w.result <- result{err: errc("CIRCULATION_EXPIRED")}
		return
	}
	ctx, cancel := context.WithTimeout(w.ctx, 15*time.Second)
	defer cancel()
	r, e := s.dispatch(ctx, w.cap, w.payload)
	if e == nil && r == nil {
		e = errc("CIRCULATION_UNCONFIRMED")
	}
	if e == nil && w.cap == Event {
		r["sourceSubscriberInvocations"] = 1
		r["eventId"] = w.payload["eventId"]
		r["correlationId"] = w.payload["correlationId"]
	}
	w.result <- result{p: r, err: e}
}
func (s *Source) eventWorker() {
	for {
		select {
		case <-s.stop:
			return
		case w := <-s.events:
			s.execute(w)
		}
	}
}
func (s *Source) signal() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}
func (s *Source) controlWorker() {
	for {
		select {
		case <-s.stop:
			return
		case <-s.wake:
		}
		for {
			select {
			case <-s.stop:
				return
			default:
			}
			s.mu.Lock()
			if len(s.controls) == 0 {
				s.mu.Unlock()
				break
			}
			w := s.controls[0]
			s.controls = s.controls[1:]
			pending := len(s.controls) > 0
			s.mu.Unlock()
			if pending {
				s.signal()
			}
			s.execute(w)
		}
	}
}
func (s *Source) submit(ctx context.Context, cap, target string, p map[string]any, priority float64) (map[string]any, error) {
	if ctx == nil || s.dispatch == nil || !domains[target] || target == "N07" {
		return nil, errc("CIRCULATION_IDENTITY")
	}
	select {
	case <-s.stop:
		return nil, errc("CIRCULATION_DISABLED")
	default:
	}
	w := sourceWork{ctx: ctx, cap: cap, payload: p, priority: priority, created: time.Now(), result: make(chan result, 1)}
	if cap == Event {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-s.stop:
			return nil, errc("CIRCULATION_DISABLED")
		case s.events <- w:
		default:
			return nil, errc("CIRCULATION_CAPACITY")
		}
	} else {
		s.mu.Lock()
		if len(s.controls) >= 32 {
			s.mu.Unlock()
			return nil, errc("CIRCULATION_CAPACITY")
		}
		s.controls = append(s.controls, w)
		sort.SliceStable(s.controls, func(i, j int) bool { return s.controls[i].priority > s.controls[j].priority })
		s.mu.Unlock()
		s.signal()
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-s.stop:
		return nil, errc("CIRCULATION_DISABLED")
	case r := <-w.result:
		return r.p, r.err
	}
}
func (s *Source) Publish(ctx context.Context, target string, data map[string]any) (map[string]any, error) {
	raw, e := json.Marshal(data)
	if e != nil || data == nil || len(raw) > 4096 {
		return nil, errc("CIRCULATION_PAYLOAD_BOUND")
	}
	var snapshot map[string]any
	if json.Unmarshal(raw, &snapshot) != nil {
		return nil, errc("CIRCULATION_PAYLOAD_INVALID")
	}
	id, e := newSourceID()
	if e != nil {
		return nil, e
	}
	corr, e := newSourceID()
	if e != nil {
		return nil, e
	}
	return s.submit(ctx, Event, target, map[string]any{"origin": "N07", "target": target, "eventId": id, "correlationId": corr, "type": "soul.observation", "data": snapshot}, 0)
}
func (s *Source) Regulate(ctx context.Context, target string, f, p float64) (map[string]any, error) {
	if math.IsNaN(f) || math.IsNaN(p) || f < .1 || f > 1 || p < 0 || p > 1 {
		return nil, errc("CIRCULATION_CONTROL_INVALID")
	}
	id, e := newSourceID()
	if e != nil {
		return nil, e
	}
	corr, e := newSourceID()
	if e != nil {
		return nil, e
	}
	return s.submit(ctx, Control, target, map[string]any{"origin": "N07", "target": target, "commandId": id, "causationId": corr, "command": "calm", "processingRateFactor": f, "priority": p}, p)
}
