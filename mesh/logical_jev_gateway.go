package mesh

// JEV is a logical owner; N07 is its physical Mesh mediator. This local
// ingress adds no transport, provider or independent service.
import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/circulation"
	"github.com/divibisoul/Orquestrador-/protocol"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

const JEVLogicalOriginPath = "/mesh/origin/circulation"

var logicalID = regexp.MustCompile("^[A-Za-z0-9._:-]{1,128}$")
var logicalSignature = regexp.MustCompile("^[a-f0-9]{64}$")

type jevLogicalRequest struct {
	Origin        string         `json:"origin"`
	Target        string         `json:"target"`
	Capability    string         `json:"capability"`
	CorrelationID string         `json:"correlation_id"`
	IssuedAt      int64          `json:"issued_at_ms"`
	ID            string         `json:"id"`
	Payload       map[string]any `json:"payload"`
}
type jevLogicalGateway struct {
	key      string
	clock    func() time.Time
	dispatch func(context.Context, jevLogicalRequest) (map[string]any, error)
	mu       sync.Mutex
	seen     map[string]time.Time
	active   int
}

func logicalMAC(key string, b []byte) string {
	m := hmac.New(sha256.New, []byte(key))
	m.Write(b)
	return hex.EncodeToString(m.Sum(nil))
}
func logicalHash(b []byte) string { d := sha256.Sum256(b); return hex.EncodeToString(d[:]) }
func newJEVLogicalGateway(key string, clock func() time.Time, dispatch func(context.Context, jevLogicalRequest) (map[string]any, error)) *jevLogicalGateway {
	return &jevLogicalGateway{key: key, clock: clock, dispatch: dispatch, seen: map[string]time.Time{}}
}
func logicalExact(p map[string]any, fields ...string) bool {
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
func logicalTarget(t string) bool {
	return t == "SARA" || t == "CCRO" || regexp.MustCompile("^N0[1-7]$").MatchString(t)
}
func (g *jevLogicalGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" || r.URL.Path != JEVLogicalOriginPath {
		writeMeshJSON(w, 405, map[string]any{"code": "CIRCULATION_METHOD"})
		return
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || host != "127.0.0.1" || len(g.key) < 32 {
		writeMeshJSON(w, 403, map[string]any{"code": "CIRCULATION_AUTH_REQUIRED"})
		return
	}
	raw, err := ioReadLimited(r.Body, 16384)
	if err != nil {
		writeMeshJSON(w, 413, map[string]any{"code": "CIRCULATION_PAYLOAD_BOUND"})
		return
	}
	sig := r.Header.Get("X-Logical-Origin-Hmac")
	if !logicalSignature.MatchString(sig) || !hmac.Equal([]byte(logicalMAC(g.key, raw)), []byte(sig)) {
		writeMeshJSON(w, 403, map[string]any{"code": "CIRCULATION_AUTH_REQUIRED"})
		return
	}
	var p jevLogicalRequest
	var fields map[string]any
	if json.Unmarshal(raw, &p) != nil || json.Unmarshal(raw, &fields) != nil {
		writeMeshJSON(w, 422, map[string]any{"code": "CIRCULATION_IDENTITY"})
		return
	}
	common := map[string]any{"origin": p.Origin, "target": p.Target, "capability": p.Capability, "correlationId": p.CorrelationID, "requestSha256": logicalHash(raw), "gateway": "N07"}
	respond := func(status int, code string, payload map[string]any) {
		rec := cloneMap(common)
		if status == 200 {
			rec["state"] = "RECEIPT_RECEIVED"
			rec["payload"] = payload
		} else {
			rec["state"] = "REJECTED"
			rec["code"] = code
		}
		b, e := json.Marshal(rec)
		if e != nil || len(b) > 65536 {
			status = 502
			rec = cloneMap(common)
			rec["state"] = "REJECTED"
			rec["code"] = "CIRCULATION_OWNER_RECEIPT_BOUND"
			b, _ = json.Marshal(rec)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Logical-Receipt-Hmac", logicalMAC(g.key, append([]byte("soul.logical.gateway/1/receipt\n"), b...)))
		w.WriteHeader(status)
		_, _ = w.Write(b)
	}
	now := g.clock()
	if !logicalExact(fields, "origin", "target", "capability", "correlation_id", "issued_at_ms", "id", "payload") || p.Origin != "JEV" || !logicalTarget(p.Target) || !logicalID.MatchString(p.ID) || !logicalID.MatchString(p.CorrelationID) || p.IssuedAt < now.UnixMilli()-30000 || p.IssuedAt > now.UnixMilli()+30000 || p.Payload == nil {
		respond(422, "CIRCULATION_IDENTITY", nil)
		return
	}
	if p.Capability == "mesh.ping" {
		if len(p.Payload) != 0 {
			respond(422, "CIRCULATION_IDENTITY", nil)
			return
		}
	} else {
		body, bok := p.Payload["body_b64"].(string)
		proof, pok := p.Payload["originProof"].(string)
		if (p.Capability != circulation.Event && p.Capability != circulation.Control) || !logicalExact(p.Payload, "origin", "target", "body_b64", "originProof") || p.Payload["origin"] != "JEV" || p.Payload["target"] != p.Target || !bok || len(body) > 10924 || !pok || !logicalSignature.MatchString(proof) {
			respond(422, "CIRCULATION_IDENTITY", nil)
			return
		}
	}
	g.mu.Lock()
	for id, t := range g.seen {
		if now.Sub(t) >= 120*time.Second {
			delete(g.seen, id)
		}
	}
	if _, ok := g.seen[p.ID]; ok {
		g.mu.Unlock()
		respond(409, "CIRCULATION_DUPLICATE", nil)
		return
	}
	if len(g.seen) >= 4096 || g.active >= 3 {
		g.mu.Unlock()
		respond(429, "CIRCULATION_CAPACITY", nil)
		return
	}
	g.seen[p.ID] = now
	g.active++
	g.mu.Unlock()
	defer func() { g.mu.Lock(); g.active--; g.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	out, e := g.dispatch(ctx, p)
	if e != nil {
		code := e.Error()
		status := 502
		switch code {
		case "CIRCULATION_AUTH_REQUIRED":
			status = 403
		case "CIRCULATION_RATE_LIMIT", "CIRCULATION_CAPACITY":
			status = 429
		case "CIRCULATION_DUPLICATE":
			status = 409
		case "CIRCULATION_CONFIG_INVALID":
			status = 503
		default:
			code = "CIRCULATION_OWNER_REJECTED"
		}
		respond(status, code, nil)
		return
	}
	if out == nil {
		respond(502, "CIRCULATION_OWNER_RECEIPT_INVALID", nil)
		return
	}
	respond(200, "", out)
}
func (g *FederatedGateway) jevLogicalIngress() *jevLogicalGateway {
	key := os.Getenv("SOUL_LOGICAL_JEV_GATEWAY_KEY")
	host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
	if os.Getenv("SOUL_ORIGIN_CIRCULATION_V3_ENABLED") != "true" || os.Getenv("SOUL_N01_CIRCULATION_ENABLED") != "true" || host != "127.0.0.1" || len(key) < 32 || len(g.base.Secret) < 32 || g.base.OriginCirculation["JEV"] == nil {
		return nil
	}
	for _, kv := range os.Environ() {
		n, v, _ := strings.Cut(kv, "=")
		if v == key && n != "SOUL_LOGICAL_JEV_GATEWAY_KEY" && (strings.Contains(n, "KEY") || strings.Contains(n, "SECRET") || strings.Contains(n, "TOKEN")) {
			return nil
		}
	}
	return newJEVLogicalGateway(key, time.Now, g.dispatchJEVLogical)
}
func (g *FederatedGateway) dispatchJEVLogical(ctx context.Context, r jevLogicalRequest) (map[string]any, error) {
	if r.Target == "N07" {
		if r.Capability == "mesh.ping" {
			return map[string]any{"ok": true, "nucleus": "N07", "contractVersion": protocol.SoulMeshContractVersion, "scope": "LOCAL_MEDIATED_NATIVE_OPERATION"}, nil
		}
		owner := g.base.OriginCirculation["JEV"]
		if owner == nil {
			return nil, errors.New("CIRCULATION_CONFIG_INVALID")
		}
		return owner.Receive(ctx, r.Capability, r.CorrelationID, r.Payload)
	}
	target, cap, payload := r.Target, r.Capability, r.Payload
	sara := target == "SARA" || target == "CCRO"
	if sara {
		target = "N01"
		if cap == "mesh.ping" {
			if r.Target == "SARA" {
				cap = "sara.audit@1.0.0"
				payload = map[string]any{"input": "autonomia transparência consentimento integridade"}
			} else {
				cap = "sara.ccro.validate@1.0.0"
				payload = map[string]any{}
			}
		} else {
			cap = "sara.origin.circulation@1.0.0"
			payload = map[string]any{"capability": r.Capability, "packet": r.Payload}
		}
	}
	validRoute := false
	for _, p := range g.peers.ConfiguredPeers() {
		if p.Nucleus == target {
			u, e := url.Parse(p.URL)
			validRoute = e == nil && u.Scheme == "http" && u.Hostname() == "127.0.0.1" && u.Port() != "" && u.User == nil && u.RawQuery == "" && u.Fragment == "" && (u.Path == "" || u.Path == "/")
		}
	}
	if !validRoute {
		return nil, errors.New("CIRCULATION_CONFIG_INVALID")
	}
	env, e := g.peers.CallWithCorrelation(ctx, target, cap, payload, r.CorrelationID)
	if e != nil {
		if p, ok := env["payload"].(map[string]any); ok {
			if code, ok := p["code"].(string); ok {
				switch code {
				case "CIRCULATION_AUTH_REQUIRED", "CIRCULATION_RATE_LIMIT", "CIRCULATION_CAPACITY", "CIRCULATION_DUPLICATE":
					return nil, errors.New(code)
				case "CIRCULATION_OWNER_REJECTED":
					if strings.Contains(e.Error(), "429") {
						return nil, errors.New("CIRCULATION_RATE_LIMIT")
					}
				}
			}
		}
		return nil, errors.New("CIRCULATION_OWNER_REJECTED")
	}
	out, ok := env["payload"].(map[string]any)
	if !ok {
		return nil, errors.New("CIRCULATION_OWNER_REJECTED")
	}
	if sara && r.Capability == "mesh.ping" {
		if out["owner"] != "SARA" || out["gateway"] != "N01" || out["correlationId"] != r.CorrelationID || out["upstreamCorrelationVerified"] != true {
			return nil, errors.New("CIRCULATION_OWNER_REJECTED")
		}
		out, ok = out["payload"].(map[string]any)
		if !ok {
			return nil, errors.New("CIRCULATION_OWNER_REJECTED")
		}
	}
	return out, nil
}
