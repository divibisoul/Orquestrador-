package backend

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

type SARAFederatedCall func(context.Context, string, string, map[string]any, string) (map[string]any, error)
type SaraMeshRouting struct {
	Mode       string
	ready      bool
	canary     map[string]bool
	call       SARAFederatedCall
	continuity *continuityScope
}

func (p *SARAProxy) ConfigureMeshFromEnv(call SARAFederatedCall, ready bool) error {
	mode := strings.TrimSpace(os.Getenv("SOUL_SARA_MESH_MODE"))
	if mode == "" {
		mode = "direct"
	}
	if mode != "direct" && mode != "shadow" && mode != "canary" && mode != "active" {
		return errors.New("SARA_MESH_MODE_INVALID")
	}
	selected := map[string]bool{}
	for _, value := range strings.Split(os.Getenv("SOUL_SARA_MESH_CANARY"), ",") {
		if s := strings.TrimSpace(value); s != "" {
			selected[s] = true
		}
	}
	p.MeshRouting = &SaraMeshRouting{Mode: mode, ready: ready, canary: selected, call: call, continuity: newContinuityScope()}
	return nil
}
func (r *SaraMeshRouting) selected(capability string) bool {
	return r != nil && (r.Mode == "active" || (r.Mode == "canary" && r.canary[capability]))
}
func saraMeshRoute(method, path string, body any) (string, map[string]any, bool) {
	routes := map[string]string{"GET /v1/state": "sara.state", "GET /v1/capabilities": "sara.capabilities", "GET /health": "sara.health",
		"POST /v1/cycle": "sara.cycle", "POST /v1/audit": "sara.audit", "POST /v1/regenerate": "sara.regenerate", "POST /v1/vagus": "sara.vagus.publish", "POST /v1/ccro/validate": "sara.ccro.validate", "GET /v1/ccro/state": "sara.ccro.describe", "POST /v1/ccro/transition": "sara.ccro.transition", "POST /v1/ccro/reopen": "sara.ccro.reopen", "POST /v1/continuity/record": "sara.continuity.record", "POST /v1/continuity/recover": "sara.continuity.recover", "GET /v1/continuity/status": "sara.continuity.status"}
	if base, ok := routes[method+" "+path]; ok {
		payload := map[string]any{}
		if body != nil {
			var valid bool
			payload, valid = body.(map[string]any)
			if !valid {
				return "", nil, false
			}
		}
		return base + "@1.0.0", payload, true
	}
	if method == http.MethodGet && strings.HasPrefix(path, "/v1/trace/") {
		cycle, err := url.PathUnescape(strings.TrimPrefix(path, "/v1/trace/"))
		if err == nil && strings.TrimSpace(cycle) != "" {
			return "sara.trace@1.0.0", map[string]any{"cycle_id": cycle}, true
		}
	}
	// Unmapped capability remains an explicit LACUNA in active mode.
	return "", nil, false
}
func (p *SARAProxy) meshRequest(ctx context.Context, capability string, payload map[string]any, correlationID string, out *map[string]any) error {
	if p.MeshRouting == nil || !p.MeshRouting.ready || p.MeshRouting.call == nil {
		return errors.New("SARA_MESH_NOT_CONFIGURED")
	}
	if ctx == nil {
		return errors.New("context is nil")
	}
	if correlationID = strings.TrimSpace(correlationID); correlationID == "" {
		correlationID = protocol.NewTraceID()
	}
	// Single attempt: capability is explicitly versioned, no mutating fallback.
	ctx, cancel := context.WithTimeout(ctx, 17*time.Second)
	defer cancel()
	nonce := ""
	if continuityMeshCapability(capability) {
		var err error
		payload, nonce, err = p.MeshRouting.continuity.seal(ctx, capability, correlationID, payload)
		if err != nil {
			return err
		}
	}
	response, err := p.MeshRouting.call(ctx, "N01", capability, payload, correlationID)
	if err != nil {
		return fmt.Errorf("SARA_MESH_EFFECT_UNCONFIRMED: %w", err)
	}
	receipt, ok := response["payload"].(map[string]any)
	if !ok || receipt["contract"] != "soul.sara.mesh-relay/1" || receipt["owner"] != "SARA" || receipt["provider"] != "SARA" || receipt["gateway"] != "N01" || receipt["capability"] != capability || receipt["correlationId"] != correlationID || receipt["upstreamCorrelationVerified"] != true {
		return errors.New("SARA_MESH_RECEIPT_INVALID")
	}
	value, ok := receipt["payload"].(map[string]any)
	if !ok {
		return errors.New("SARA_MESH_PAYLOAD_INVALID")
	}
	if nonce != "" {
		value, err = p.MeshRouting.continuity.open(capability, correlationID, nonce, value)
		if err != nil {
			return err
		}
	}
	if out != nil {
		*out = value
	}
	return nil
}
func shape(m map[string]any) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(keys, "\x00")
}
func (p *SARAProxy) request(ctx context.Context, method, path string, body any, correlationID string, out *map[string]any) error {
	if p == nil {
		return errors.New("SARA service is not configured")
	}
	capability, payload, mapped := saraMeshRoute(method, path, body)
	if p.MeshRouting != nil && p.MeshRouting.Mode == "active" && !mapped {
		return errors.New("SARA_MESH_ROUTE_LACUNA")
	}
	if mapped && continuityMeshCapability(capability) && p.ProtectedContinuityMode() {
		if err := p.MeshRouting.continuity.authorize(ctx, capability, payload); err != nil {
			return err
		}
	}
	if mapped && p.MeshRouting.selected(capability) {
		return p.meshRequest(ctx, capability, payload, correlationID, out)
	}
	if err := p.directRequest(ctx, method, path, body, correlationID, out); err != nil {
		return err
	}
	// Shadow is measurement only, GET-only. No shadow of mutative effects.
	if p.MeshRouting != nil && p.MeshRouting.Mode == "shadow" && mapped && method == http.MethodGet && out != nil {
		started := time.Now()
		var shadow map[string]any
		state := "UNCONFIRMED"
		if err := p.meshRequest(ctx, capability, payload, correlationID, &shadow); err == nil {
			state = "DIVERGED_SHAPE"
			if shape(*out) == shape(shadow) {
				state = "MATCHED_SHAPE"
			}
		}
		log.Printf("SARA Mesh shadow capability=%s status=%s latency_ms=%d scope=READ_ONLY_SHAPE_ONLY", capability, state, time.Since(started).Milliseconds())
	}
	return nil
}
