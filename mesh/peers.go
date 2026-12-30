package mesh

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

type CircuitState string

const (
	CircuitClosed   CircuitState = "closed"
	CircuitOpen     CircuitState = "open"
	CircuitHalfOpen CircuitState = "half-open"
)

const defaultDiscoveryCacheTTL = 15 * time.Second

// RouteScorer supplies a learned route weight without coupling Mesh to learning.
// Invalid or unavailable weights are treated as neutral 0.5.
type RouteScorer interface {
	Weight(source, target, capability string) float64
}

// RouteOutcomeObserver receives the outcome of a real attempted peer call.
// Observation errors never rewrite the network result.
type RouteOutcomeObserver interface {
	ObserveRoute(ctx context.Context, source, target, capability, correlation string, success bool) error
}

type AffinityCapabilityProbe func(context.Context, string) (map[string]any, error)

type PeerInfo struct {
	Nucleus    string
	URL        string
	Healthy    bool
	Latency    time.Duration
	LastError  string
	Failures   int
	Circuit    CircuitState
	RetryAfter time.Time
}

type discoveryCacheEntry struct {
	value      map[string]any
	observedAt time.Time
	expiresAt  time.Time
	generation uint64
}

type PeerClient struct {
	mu                  sync.RWMutex
	peers               map[string]PeerInfo
	client              *http.Client
	secret              string
	maxRetry            int
	cooldown            time.Duration
	discoveryMu         sync.RWMutex
	discoveryCache      map[string]discoveryCacheEntry
	discoveryCacheTTL   time.Duration
	discoveryGeneration uint64
	mycelium            *myceliumWindow
	routeMu             sync.RWMutex
	routeScorer         RouteScorer
	routeObserver       RouteOutcomeObserver
	affinityProbes      map[string]AffinityCapabilityProbe
	performanceMu       sync.Mutex
	performance         map[string]peerPerfWindow
}

func NewPeerClient(client *http.Client) (*PeerClient, error) {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	peers := map[string]PeerInfo{}
	for _, n := range []string{protocol.N01, protocol.N02, protocol.N03, protocol.N04, protocol.N05, protocol.N06} {
		if u := strings.TrimRight(strings.TrimSpace(os.Getenv("SOUL_MESH_"+n+"_URL")), "/"); u != "" {
			peers[n] = PeerInfo{Nucleus: n, URL: u, Circuit: CircuitClosed}
		}
	}
	return &PeerClient{
		peers:             peers,
		client:            client,
		secret:            strings.TrimSpace(os.Getenv("SOUL_MESH_HMAC_SECRET")),
		maxRetry:          3,
		cooldown:          30 * time.Second,
		discoveryCache:    make(map[string]discoveryCacheEntry),
		discoveryCacheTTL: defaultDiscoveryCacheTTL,
		mycelium:          newMyceliumWindow(),
		affinityProbes:    make(map[string]AffinityCapabilityProbe),
	}, nil
}

func clonePeerMap(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	copy := make(map[string]any, len(value))
	for key, item := range value {
		copy[key] = clonePeerValue(item)
	}
	return copy
}

// Discovery values are JSON-like and immutable inside the locked cache.
func clonePeerValue(value any) any {
	switch typed := value.(type) {
	case map[string]any:
		return clonePeerMap(typed)
	case []any:
		out := make([]any, len(typed))
		for i, v := range typed {
			out[i] = clonePeerValue(v)
		}
		return out
	case []string:
		return append([]string(nil), typed...)
	case map[string]string:
		out := make(map[string]string, len(typed))
		for k, v := range typed {
			out[k] = v
		}
		return out
	case []map[string]any:
		out := make([]map[string]any, len(typed))
		for i, v := range typed {
			out[i] = clonePeerMap(v)
		}
		return out
	default:
		return value
	}
}

func (p *PeerClient) Discover(ctx context.Context, nucleus string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("context is nil")
	}
	nucleus = strings.TrimSpace(nucleus)
	if nucleus == protocol.N07 {
		return nil, errors.New("N07 cannot discover itself through peer transport")
	}
	if cached, ok := p.discoveryFromCacheContext(ctx, nucleus); ok {
		return cached, nil
	}
	// A topology observation is not proof of an executable capability.
	var observed map[string]any
	var lastErr error
	for _, capability := range []string{"mesh.discovery", "mesh.describe", "mesh.handshake"} {
		result, err := p.CallWithCorrelation(ctx, nucleus, capability, map[string]any{"from": protocol.N07}, protocol.NewTraceID())
		if err != nil {
			lastErr = err
			if ctx.Err() != nil {
				break
			}
			continue
		}
		if observed == nil {
			observed = result
		}
		if _, ok := protocol.ExecutableCapabilities(result); ok {
			p.storeDiscovery(nucleus, result)
			return clonePeerMap(result), nil
		}
		// Historical N01 direct read-only list is observational only; the
		// coordinator applies its explicit legacy allowlist, never generic dispatch.
		if nucleus == protocol.N01 && capability == "mesh.discovery" && !protocol.ExecutableCapabilityFieldPresent(result) {
			direct := protocol.DirectCapabilityDescription(result)
			if _, ok := direct["capabilities"]; ok {
				break
			}
		}
	}
	if observed != nil {
		p.storeDiscovery(nucleus, observed)
		return clonePeerMap(observed), nil
	}
	if lastErr == nil {
		lastErr = errors.New("discovery unavailable")
	}
	return nil, lastErr
}
func (p *PeerClient) discoveryFromCache(nucleus string) (map[string]any, bool) {
	return p.discoveryFromCacheContext(context.Background(), nucleus)
}
func (p *PeerClient) discoveryFromCacheContext(ctx context.Context, nucleus string) (map[string]any, bool) {
	p.discoveryMu.RLock()
	entry, ok := p.discoveryCache[nucleus]
	p.discoveryMu.RUnlock()
	if !ok {
		return nil, false
	}
	now := time.Now()
	valid := now.Before(entry.expiresAt)
	if valid && p.mycelium != nil {
		proof, err := p.mycelium.proof(ctx, entry.observedAt, entry.expiresAt, now)
		// A late, stale or unconfirmed native witness never extends the TTL.
		// Monotonic elapsed time independently bounds any wall-clock projection.
		elapsed := time.Since(entry.observedAt)
		valid = err == nil && proof.Freshness == "fresh" && elapsed >= 0 && elapsed < entry.expiresAt.Sub(entry.observedAt)/2 && time.Now().Before(entry.expiresAt)
	}
	return p.completeDiscoveryRead(nucleus, entry, valid)
}

// Generation is checked under the same lock as deletion. A concurrent refresh
// cannot be removed by an older expiration or slow optional witness.
func (p *PeerClient) completeDiscoveryRead(nucleus string, entry discoveryCacheEntry, valid bool) (map[string]any, bool) {
	p.discoveryMu.Lock()
	defer p.discoveryMu.Unlock()
	current, exists := p.discoveryCache[nucleus]
	if !exists || current.generation != entry.generation {
		return nil, false
	}
	if !valid || !time.Now().Before(current.expiresAt) {
		delete(p.discoveryCache, nucleus)
		return nil, false
	}
	return clonePeerMap(current.value), true
}
func (p *PeerClient) storeDiscovery(nucleus string, value map[string]any) {
	p.discoveryMu.Lock()
	defer p.discoveryMu.Unlock()
	if p.discoveryCache == nil {
		p.discoveryCache = make(map[string]discoveryCacheEntry)
	}
	p.discoveryGeneration++
	now := time.Now()
	p.discoveryCache[nucleus] = discoveryCacheEntry{value: clonePeerMap(value), observedAt: now, expiresAt: now.Add(p.discoveryCacheTTL), generation: p.discoveryGeneration}
}

func (p *PeerClient) invalidateDiscovery(nucleus string) {
	p.discoveryMu.Lock()
	delete(p.discoveryCache, nucleus)
	p.discoveryMu.Unlock()
}

func (p *PeerClient) SetRouteScorer(scorer RouteScorer) {
	p.routeMu.Lock()
	p.routeScorer = scorer
	p.routeMu.Unlock()
}

func (p *PeerClient) SetRouteOutcomeObserver(observer RouteOutcomeObserver) {
	p.routeMu.Lock()
	p.routeObserver = observer
	p.routeMu.Unlock()
}

func (p *PeerClient) SetAffinityProbe(nucleus string, probe AffinityCapabilityProbe) {
	if p == nil {
		return
	}
	nucleus = strings.TrimSpace(nucleus)
	if nucleus == "" {
		return
	}
	p.routeMu.Lock()
	defer p.routeMu.Unlock()
	if p.affinityProbes == nil {
		p.affinityProbes = make(map[string]AffinityCapabilityProbe)
	}
	if probe == nil {
		delete(p.affinityProbes, nucleus)
		return
	}
	p.affinityProbes[nucleus] = probe
}

func (p *PeerClient) affinityProbe(nucleus string) AffinityCapabilityProbe {
	p.routeMu.RLock()
	defer p.routeMu.RUnlock()
	return p.affinityProbes[strings.TrimSpace(nucleus)]
}

func (p *PeerClient) routeHooks() (RouteScorer, RouteOutcomeObserver) {
	p.routeMu.RLock()
	defer p.routeMu.RUnlock()
	return p.routeScorer, p.routeObserver
}

func learnedRouteWeight(scorer RouteScorer, source, target, capability string) float64 {
	if scorer == nil {
		return 0.5
	}
	weight := scorer.Weight(source, target, capability)
	if math.IsNaN(weight) || math.IsInf(weight, 0) || weight < 0 || weight > 1 {
		return 0.5
	}
	return weight
}

type rankedPeer struct {
	peer   PeerInfo
	weight float64
}

func (p *PeerClient) orderedPeers(capability string) []PeerInfo {
	peers := p.ConfiguredPeers()
	scorer, _ := p.routeHooks()
	ranked := make([]rankedPeer, 0, len(peers))
	for _, peer := range peers {
		ranked = append(ranked, rankedPeer{
			peer:   peer,
			weight: learnedRouteWeight(scorer, protocol.N07, peer.Nucleus, capability),
		})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].weight != ranked[j].weight {
			return ranked[i].weight > ranked[j].weight
		}
		if ranked[i].peer.Healthy != ranked[j].peer.Healthy {
			return ranked[i].peer.Healthy
		}
		if ranked[i].peer.Latency != ranked[j].peer.Latency {
			return ranked[i].peer.Latency < ranked[j].peer.Latency
		}
		return ranked[i].peer.Nucleus < ranked[j].peer.Nucleus
	})
	out := make([]PeerInfo, 0, len(ranked))
	for _, item := range ranked {
		out = append(out, item.peer)
	}
	return out
}

func (p *PeerClient) observeRoute(target, capability, correlation string, success bool) {
	_, observer := p.routeHooks()
	if observer == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = observer.ObserveRoute(ctx, protocol.N07, target, capability, correlation, success)
}

func (p *PeerClient) Call(ctx context.Context, nucleus, capability string, payload map[string]any) (map[string]any, error) {
	return p.CallWithCorrelation(ctx, nucleus, capability, payload, protocol.NewTraceID())
}

func (p *PeerClient) CallWithCorrelation(ctx context.Context, nucleus, capability string, payload map[string]any, correlation string) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("context is nil")
	}
	nucleus = strings.TrimSpace(nucleus)
	capability = strings.TrimSpace(capability)
	correlation = strings.TrimSpace(correlation)
	if nucleus == protocol.N07 {
		return nil, errors.New("N07 cannot call itself through peer transport")
	}
	if capability == "" {
		return nil, errors.New("capability is required")
	}
	if correlation == "" {
		return nil, errors.New("correlation is required")
	}
	return p.call(ctx, nucleus, capability, payload, correlation)
}

func (p *PeerClient) CallBest(ctx context.Context, capability string, payload map[string]any, correlation string) (map[string]any, string, error) {
	if ctx == nil {
		return nil, "", errors.New("context is nil")
	}
	for _, peer := range p.orderedPeers(capability) {
		if peer.Circuit == CircuitOpen && time.Now().Before(peer.RetryAfter) {
			continue
		}
		discoveryCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		description, err := p.Discover(discoveryCtx, peer.Nucleus)
		cancel()
		if err != nil || !supportsExecutableCapability(description, capability) {
			continue
		}
		result, err := p.CallWithCorrelation(ctx, peer.Nucleus, capability, payload, correlation)
		if err == nil {
			p.observeRoute(peer.Nucleus, capability, correlation, true)
			return result, peer.Nucleus, nil
		}
		p.observeRoute(peer.Nucleus, capability, correlation, false)
		if !peerReadOnly(capability) {
			return result, peer.Nucleus, fmt.Errorf("peer effect unconfirmed; no failover: %w", err)
		}
	}
	return nil, "", fmt.Errorf("no healthy peer exposes executable capability: %s", capability)
}

func supportsExecutableCapability(description map[string]any, capability string) bool {
	capability = strings.TrimSpace(capability)
	if capability == "" {
		return false
	}
	items, ok := protocol.ExecutableCapabilities(description)
	if !ok {
		return false
	}
	requestedName, requestedVersion := splitPeerCapabilityVersion(capability)
	for _, item := range items {
		name, version := splitPeerCapabilityVersion(item)
		if name == requestedName && (requestedVersion == "" || requestedVersion == version) {
			return true
		}
	}
	return false
}

func splitPeerCapabilityVersion(value string) (string, string) {
	parts := strings.SplitN(strings.TrimSpace(value), "@", 2)
	if len(parts) == 1 {
		return parts[0], ""
	}
	return parts[0], parts[1]
}

func peerReadOnly(capability string) bool {
	switch strings.TrimSpace(capability) {
	case "mesh.ping", "mesh.handshake", "mesh.health", "mesh.describe", "mesh.discovery", "mesh.capabilities",
		"capability.list", "mesh.resident.describe@1.0.0", "sara.health", "sara.state", "sara.capabilities", "sara.trace",
		"learning.stats@1.0.0", "learning.routes@1.0.0", "neural.parameters@1.0.0":
		return true
	default:
		return false
	}
}

func (p *PeerClient) call(ctx context.Context, nucleus, capability string, payload map[string]any, correlation string) (map[string]any, error) {
	p.mu.RLock()
	peer, ok := p.peers[nucleus]
	p.mu.RUnlock()
	if !ok {
		return nil, errors.New("peer not configured: " + nucleus)
	}
	if peer.Circuit == CircuitOpen {
		if time.Now().Before(peer.RetryAfter) {
			return nil, fmt.Errorf("peer circuit open: %s", nucleus)
		}
		p.mu.Lock()
		peer = p.peers[nucleus]
		peer.Circuit = CircuitHalfOpen
		p.peers[nucleus] = peer
		p.mu.Unlock()
	}
	if p.secret == "" {
		return nil, errors.New("SOUL_MESH_HMAC_SECRET is not configured")
	}

	var lastErr error
	maxAttempts := 1
	if peerReadOnly(capability) && p.maxRetry > 1 {
		maxAttempts = p.maxRetry
	}
	messageID := protocol.NewTraceID()
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		nonce := protocol.NewTraceID()
		wirePayload := payload
		if wirePayload == nil {
			wirePayload = map[string]any{}
		}
		wire := canonicalWireEnvelope{Protocol: "soul-mesh/1", ContractVersion: protocol.SoulMeshContractVersion, ID: messageID, CorrelationID: correlation, Source: protocol.N07, Target: nucleus, Kind: "request", Capability: capability, Payload: wirePayload, Timestamp: time.Now().UnixMilli(), Transport: "HTTP", Nonce: nonce,
			Meta: map[string]any{"runtime": "Orquestrador-", "transport": "HTTP", "encoding": "json", "version": protocol.SoulMeshContractVersion, "nonce": nonce, "traceId": correlation}}
		unsigned, err := canonicalN01Bytes(wire, nonce)
		if err != nil {
			return nil, err
		}
		mac := hmac.New(sha256.New, []byte(p.secret))
		_, _ = mac.Write(unsigned)
		wire.HMAC = hex.EncodeToString(mac.Sum(nil))
		body, err := json.Marshal(wire)
		if err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, peer.URL+"/api/soul-mesh", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Soul-Contract-Version", protocol.SoulMeshContractVersion)
		req.Header.Set("X-Soul-Correlation-Id", correlation)
		req.Header.Set("X-Soul-Mesh-Nonce", nonce)
		req.Header.Set("X-Soul-Mesh-HMAC", wire.HMAC)
		if token := strings.TrimSpace(os.Getenv("SOUL_MESH_" + nucleus + "_TOKEN")); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		} else if token := strings.TrimSpace(os.Getenv("SOUL_MESH_TOKEN")); token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		started := time.Now()
		resp, err := p.client.Do(req)
		latency := time.Since(started)
		if err != nil {
			lastErr = err
			p.recordFailure(nucleus, latency, err.Error())
			if attempt < maxAttempts {
				if err := waitBackoff(ctx, attempt); err != nil {
					return nil, err
				}
				continue
			}
			return nil, err
		}
		var result map[string]any
		decodeErr := jsonDecodeLimited(resp, &result)
		resp.Body.Close()
		if decodeErr != nil {
			lastErr = decodeErr
			p.recordFailure(nucleus, latency, decodeErr.Error())
			if attempt < maxAttempts {
				if err := waitBackoff(ctx, attempt); err != nil {
					return nil, err
				}
				continue
			}
			return nil, decodeErr
		}
		if result["contractVersion"] != protocol.SoulMeshContractVersion {
			lastErr = errors.New("mesh response contract version mismatch")
			p.recordFailure(nucleus, latency, lastErr.Error())
			return nil, lastErr
		}
		if result["protocol"] != "soul-mesh/1" {
			lastErr = errors.New("mesh response protocol mismatch")
			p.recordFailure(nucleus, latency, lastErr.Error())
			return nil, lastErr
		}
		if result["correlationId"] != correlation {
			lastErr = errors.New("peer correlation mismatch")
			p.recordFailure(nucleus, latency, lastErr.Error())
			return nil, lastErr
		}
		if result["source"] != nucleus || result["target"] != protocol.N07 || result["capability"] != capability {
			lastErr = errors.New("mesh response identity or capability mismatch")
			p.recordFailure(nucleus, latency, lastErr.Error())
			return nil, lastErr
		}
		if result["kind"] != "response" && result["kind"] != "error" {
			lastErr = errors.New("mesh response kind mismatch")
			p.recordFailure(nucleus, latency, lastErr.Error())
			return nil, lastErr
		}
		if err := verifyResponseHMAC(result, p.secret); err != nil {
			lastErr = err
			p.recordFailure(nucleus, latency, err.Error())
			return nil, err
		}
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			lastErr = fmt.Errorf("peer request failed: %s", resp.Status)
			p.recordFailure(nucleus, latency, lastErr.Error())
			if attempt < maxAttempts && (resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500) {
				if err := waitBackoff(ctx, attempt); err != nil {
					return nil, err
				}
				continue
			}
			return result, lastErr
		}
		if result["kind"] == "error" {
			p.observeAuthenticatedPerformance(nucleus, time.Since(started), false)
			p.recordSuccess(nucleus, latency)
			return result, fmt.Errorf("peer authenticated error: %s/%s", nucleus, capability)
		}
		// Measure only after the envelope and HMAC were verified.
		p.observeAuthenticatedPerformance(nucleus, time.Since(started), true)
		p.recordSuccess(nucleus, latency)
		return result, nil
	}
	if lastErr == nil {
		lastErr = errors.New("mesh request failed")
	}
	return nil, lastErr
}

func jsonDecodeLimited(resp *http.Response, out *map[string]any) error {
	if resp == nil || resp.Body == nil {
		return errors.New("empty peer response")
	}
	if resp.ContentLength > 1<<20 {
		return errors.New("peer response exceeds configured limit")
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(out)
}

func waitBackoff(ctx context.Context, attempt int) error {
	delay := time.Duration(1<<uint(attempt-1)) * 250 * time.Millisecond
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func (p *PeerClient) recordSuccess(nucleus string, latency time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	peer, ok := p.peers[nucleus]
	if !ok {
		return
	}
	peer.Healthy = true
	peer.Latency = latency
	peer.LastError = ""
	peer.Failures = 0
	peer.Circuit = CircuitClosed
	peer.RetryAfter = time.Time{}
	p.peers[nucleus] = peer
}

func (p *PeerClient) recordFailure(nucleus string, latency time.Duration, lastError string) {
	p.observeAuthenticatedPerformance(nucleus, latency, false)
	p.invalidateDiscovery(nucleus)
	p.mu.Lock()
	defer p.mu.Unlock()
	peer, ok := p.peers[nucleus]
	if !ok {
		return
	}
	peer.Healthy = false
	peer.Latency = latency
	peer.LastError = lastError
	peer.Failures++
	if peer.Failures >= 3 {
		peer.Circuit = CircuitOpen
		peer.RetryAfter = time.Now().Add(p.cooldown)
	}
	p.peers[nucleus] = peer
}

func verifyResponseHMAC(result map[string]any, secret string) error {
	hmacValue, _ := result["hmac"].(string)
	nonce, _ := result["nonce"].(string)
	if hmacValue == "" || nonce == "" {
		return errors.New("peer response HMAC credentials are missing")
	}
	if _, err := hex.DecodeString(hmacValue); err != nil {
		return fmt.Errorf("invalid peer response HMAC encoding: %w", err)
	}
	timestamp, ok := result["timestamp"].(float64)
	if !ok {
		return errors.New("peer response timestamp is invalid")
	}
	if delta := time.Now().UnixMilli() - int64(timestamp); delta > 30000 || delta < -30000 {
		return errors.New("peer response timestamp outside accepted clock skew")
	}
	id, _ := result["id"].(string)
	source, _ := result["source"].(string)
	target, _ := result["target"].(string)
	correlation, _ := result["correlationId"].(string)
	capability, _ := result["capability"].(string)
	kind, _ := result["kind"].(string)
	typ := "TASK_RESULT"
	if kind == "error" {
		typ = "ERROR"
	}
	payload := map[string]any{}
	if value, ok := result["payload"].(map[string]any); ok {
		payload = value
	}
	env := protocol.MeshEnvelope{Version: protocol.SoulMeshVersion, ContractVersion: protocol.SoulMeshContractVersion, MessageID: id, Source: source, Target: target, Timestamp: int64(timestamp), Nonce: nonce, CorrelationID: correlation, Type: typ, HMAC: hmacValue, Payload: map[string]any{"capability": capability, "payload": payload}}
	return protocol.VerifyHMAC(env, secret, time.Now())
}

func (p *PeerClient) ConfiguredPeers() []PeerInfo {
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]PeerInfo, 0, len(p.peers))
	for _, peer := range p.peers {
		out = append(out, peer)
	}
	return out
}
