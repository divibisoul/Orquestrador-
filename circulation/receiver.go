// Package circulation implements N07's opt-in process-local observation subscriber
// and separate Vagus admission controller. It does not replace NATS/SARA or
// regulate global scheduler/GPU state.
package circulation

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"math"
	"regexp"
	"sync"
	"time"
)

const Event = "soul.event.deliver@1.0.0"
const Control = "soul.vagus.regulate@1.0.0"

var ident = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)

func proof(key, domain, cap, corr, b64 string) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("soul.n01.circulation/2" + domain + "\n" + cap + "\n" + corr + "\n" + b64))
	return hex.EncodeToString(m.Sum(nil))
}
func originProof(key, origin, target, domain, cap, corr, b64 string) string {
	if origin == "N01" {
		return proof(key, domain, cap, corr, b64)
	}
	m := hmac.New(sha256.New, []byte(key))
	m.Write([]byte("soul.circulation/3" + domain + "\n" + origin + "\n" + target + "\n" + cap + "\n" + corr + "\n" + b64))
	return hex.EncodeToString(m.Sum(nil))
}
func NativeOrigin(origin string) bool { return regexp.MustCompile("^N0[1-6]$").MatchString(origin) }

var logicalMediator = map[string]string{"SARA": "N01", "CCRO": "N01", "JEV": "N07"}

func ResolveOrigin(physical string, payload map[string]any, enableLogical bool) (string, bool) {
	claimed, _ := payload["origin"].(string)
	if mediator, ok := logicalMediator[claimed]; ok {
		return claimed, enableLogical && physical == mediator
	}
	return physical, NativeOrigin(physical)
}
func ownerOrigin(origin string) bool {
	_, ok := logicalMediator[origin]
	return NativeOrigin(origin) || ok
}
func goodID(v any) bool { s, ok := v.(string); return ok && ident.MatchString(s) }
func exact(p map[string]any, fields ...string) bool {
	if len(p) != len(fields) {
		return false
	}
	for _, k := range fields {
		if _, ok := p[k]; !ok {
			return false
		}
	}
	return true
}
func errc(code string) error { return errors.New(code) }
func validate(key, origin, cap, corr string, outer map[string]any) (map[string]any, string, error) {
	if len(key) < 32 || !ownerOrigin(origin) || !goodID(corr) || !exact(outer, "origin", "target", "body_b64", "originProof") || outer["origin"] != origin || outer["target"] != "N07" {
		return nil, "", errc("CIRCULATION_IDENTITY")
	}
	b64, ok := outer["body_b64"].(string)
	sig, sok := outer["originProof"].(string)
	if !ok || !sok || len(b64) > 12288 || !hmac.Equal([]byte(originProof(key, origin, "N07", "", cap, corr, b64)), []byte(sig)) {
		return nil, "", errc("CIRCULATION_AUTH_REQUIRED")
	}
	raw, e := base64.StdEncoding.Strict().DecodeString(b64)
	if e != nil || len(raw) > 8192 || base64.StdEncoding.EncodeToString(raw) != b64 {
		return nil, "", errc("CIRCULATION_PAYLOAD_BOUND")
	}
	var p map[string]any
	if json.Unmarshal(raw, &p) != nil || p == nil {
		return nil, "", errc("CIRCULATION_PAYLOAD_INVALID")
	}
	if p["origin"] != origin || p["target"] != "N07" {
		return nil, "", errc("CIRCULATION_IDENTITY")
	}
	if cap == Event {
		if !exact(p, "origin", "target", "eventId", "correlationId", "type", "data") || !goodID(p["eventId"]) || p["correlationId"] != corr || p["type"] != "soul.observation" {
			return nil, "", errc("CIRCULATION_EVENT_INVALID")
		}
		data, ok := p["data"].(map[string]any)
		if !ok || data == nil {
			return nil, "", errc("CIRCULATION_EVENT_INVALID")
		}
		b, _ := json.Marshal(data)
		if len(b) > 4096 {
			return nil, "", errc("CIRCULATION_PAYLOAD_BOUND")
		}
		return p, p["eventId"].(string), nil
	}
	if cap != Control || !exact(p, "origin", "target", "commandId", "causationId", "command", "processingRateFactor", "priority") || !goodID(p["commandId"]) || p["causationId"] != corr || p["command"] != "calm" {
		return nil, "", errc("CIRCULATION_CONTROL_INVALID")
	}
	f, fok := p["processingRateFactor"].(float64)
	pr, pok := p["priority"].(float64)
	if !fok || !pok || math.IsNaN(f) || math.IsNaN(pr) || f < .1 || f > 1 || pr < 0 || pr > 1 {
		return nil, "", errc("CIRCULATION_CONTROL_INVALID")
	}
	return p, p["commandId"].(string), nil
}

type task struct {
	ctx                     context.Context
	cap, corr, id, bodyHash string
	p                       map[string]any
	result                  chan result
}
type result struct {
	p   map[string]any
	err error
}
type Receiver struct {
	key    string
	origin string
	clock  func() time.Time
	q      chan task
	stop   chan struct{}
	once   sync.Once
	matrixReview MatrixContextReviewer
}

func NewReceiver(key string, clock func() time.Time) *Receiver {
	return NewOriginReceiver(key, "N01", clock)
}
func NewOriginReceiver(key, origin string, clock func() time.Time) *Receiver {
	return NewOriginReceiverWithMatrixReview(key, origin, clock, nil)
}
func NewOriginReceiverWithMatrixReview(key, origin string, clock func() time.Time, review MatrixContextReviewer) *Receiver {
	r := &Receiver{key: key, origin: origin, clock: clock, q: make(chan task, 3), stop: make(chan struct{}), matrixReview: review}
	go r.run()
	return r
}
func (r *Receiver) Close() { r.once.Do(func() { close(r.stop) }) }
func (r *Receiver) Receive(ctx context.Context, cap, corr string, outer map[string]any) (map[string]any, error) {
	p, id, e := validate(r.key, r.origin, cap, corr, outer)
	if e != nil {
		return nil, e
	}
	response := make(chan result, 1)
	raw, _ := base64.StdEncoding.DecodeString(outer["body_b64"].(string))
	if cap == Event && isMatrixContext(p) {
		if r.origin != "CCRO" || r.matrixReview == nil {
			return nil, errc("CIRCULATION_AUTH_REQUIRED")
		}
		canonical, err := json.Marshal(p)
		if err != nil || !bytes.Equal(canonical, raw) {
			return nil, errc("CIRCULATION_PAYLOAD_INVALID")
		}
	}
	digest := sha256.Sum256(raw)
	t := task{ctx, cap, corr, id, hex.EncodeToString(digest[:]), p, response}
	select {
	case <-ctx.Done():
		return nil, errc("CIRCULATION_UNCONFIRMED")
	case <-r.stop:
		return nil, errc("CIRCULATION_DISABLED")
	case r.q <- t:
	default:
		return nil, errc("CIRCULATION_CAPACITY")
	}
	select {
	case <-ctx.Done():
		return nil, errc("CIRCULATION_UNCONFIRMED")
	case <-r.stop:
		return nil, errc("CIRCULATION_DISABLED")
	case v := <-response:
		return v.p, v.err
	}
}
func (r *Receiver) run() {
	seen := map[string]time.Time{}
	limit, used := 8, 0
	var expires time.Time
	history := make([]map[string]any, 0, 100)
	for {
		select {
		case <-r.stop:
			return
		case t := <-r.q:
			if t.ctx.Err() != nil {
				t.result <- result{err: errc("CIRCULATION_UNCONFIRMED")}
				continue
			}
			now := r.clock()
			for k, v := range seen {
				if now.Sub(v) >= 120*time.Second {
					delete(seen, k)
				}
			}
			if _, ok := seen[t.id]; ok {
				t.result <- result{err: errc("CIRCULATION_DUPLICATE")}
				continue
			}
			if len(seen) >= 4096 {
				t.result <- result{err: errc("CIRCULATION_CAPACITY")}
				continue
			}
			seen[t.id] = now
			if !now.Before(expires) {
				limit, used = 8, 0
				expires = now.Add(10 * time.Second)
			}
			var rec map[string]any
			if t.cap == Event {
				causal, err := validateCausalObservation(t.p["data"].(map[string]any), t.id, r.origin, "N07", now)
				if err != nil { t.result <- result{err:err}; continue }
				if used >= limit {
					t.result <- result{err: errc("CIRCULATION_RATE_LIMIT")}
					continue
				}
				if err := n07CausalLedger.admit(causal,now);err != nil {t.result <- result{err:err};continue}
				used++
				// This worker is the owner-local event subscriber: consume the input, record its digest.
				b, _ := json.Marshal(t.p["data"])
				d := sha256.Sum256(b)
				rec = map[string]any{"state": "CONSUMED", "consumer": "N07", "eventId": t.id, "correlationId": t.corr, "scope": "PROCESS_LOCAL_OBSERVATION_SUBSCRIBER", "dataSha256": hex.EncodeToString(d[:])}
				if isMatrixContext(t.p) {
					if r.origin != "CCRO" || r.matrixReview == nil {
						t.result <- result{err: errc("CIRCULATION_AUTH_REQUIRED")}
						continue
					}
					reviewed, err := r.matrixReview(t.ctx, t.id, t.corr, t.bodyHash, t.p["data"].(map[string]any))
					if err != nil {
						t.result <- result{err: err}
						continue
					}
					rec["matrix_context_review"] = reviewed
				}
			} else {
				before := limit
				after := int(math.Floor(8 * t.p["processingRateFactor"].(float64)))
				if after < 1 {
					after = 1
				}
				state := "NO_EFFECT"
				if before != after {
					limit, used = after, 0
					expires = now.Add(10 * time.Second)
					state = "APPLIED"
				}
				rec = map[string]any{"state": state, "target": "N07", "commandId": t.id, "causationId": t.corr, "effect": "OBSERVATION_ADMISSION_LIMIT", "before": before, "after": after, "ttlSeconds": 10, "scope": "PROCESS_LOCAL_FEDERATED_OBSERVATION_ADMISSION_ONLY"}
			}
			if r.origin != "N01" {
				rec["origin"] = r.origin
				rec["bodySha256"] = t.bodyHash
			}
			if len(history) == 100 {
				copy(history, history[1:])
				history = history[:99]
			}
			history = append(history, rec)
			raw, e := json.Marshal(rec)
			if e != nil {
				t.result <- result{err: errc("CIRCULATION_UNCONFIRMED")}
				continue
			}
			b64 := base64.StdEncoding.EncodeToString(raw)
			t.result <- result{p: map[string]any{"receipt_b64": b64, "consumerProof": originProof(r.key, r.origin, "N07", "/receipt", t.cap, t.corr, b64)}}
		}
	}
}
