package mesh

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/divibisoul/Orquestrador-/circulation"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/protocol"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HTTPGateway struct {
	Engine                    *orchestrator.Engine
	Secret                    string
	AllowUnauthenticatedLocal bool
	N01Circulation            *circulation.Receiver
	OriginCirculation         map[string]*circulation.Receiver
}
type canonicalWireEnvelope struct {
	Protocol        string            `json:"protocol"`
	ContractVersion string            `json:"contractVersion"`
	ID              string            `json:"id"`
	MessageID       string            `json:"messageId"`
	CorrelationID   string            `json:"correlationId"`
	Source          string            `json:"source"`
	Target          string            `json:"target"`
	Kind            string            `json:"kind"`
	Type            string            `json:"type"`
	Capability      string            `json:"capability"`
	Payload         map[string]any    `json:"payload"`
	Timestamp       int64             `json:"timestamp"`
	Transport       any               `json:"transport"`
	Nonce           string            `json:"nonce"`
	HMAC            string            `json:"hmac"`
	Meta            map[string]any    `json:"meta,omitempty"`
	Metadata        map[string]string `json:"metadata,omitempty"`
	Operation       string            `json:"operation,omitempty"`
}

var headerNonceMu sync.Mutex
var seenHeaderNonces = map[string]int64{}

const headerNonceReplayWindowMs = int64(120000)

func NewHTTPGateway(engine *orchestrator.Engine) *HTTPGateway {
	g := &HTTPGateway{Engine: engine, Secret: strings.TrimSpace(os.Getenv("SOUL_MESH_HMAC_SECRET")), AllowUnauthenticatedLocal: strings.EqualFold(strings.TrimSpace(os.Getenv("N07_MESH_ALLOW_UNAUTH_LOCAL")), "true")}
	key := os.Getenv("SOUL_N01_CIRCULATION_N07_KEY")
	host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
	if os.Getenv("SOUL_N01_CIRCULATION_ENABLED") == "true" && host == "127.0.0.1" && len(g.Secret) >= 32 && len(key) >= 32 && key != g.Secret && key != os.Getenv("SOUL_MESH_TOKEN") && key != os.Getenv("SOUL_N01_CIRCULATION_KEY") && key != os.Getenv("N07_APP_TOKEN") {
		g.N01Circulation = circulation.NewReceiver(key, time.Now)
	}
	g.OriginCirculation = map[string]*circulation.Receiver{}
	if os.Getenv("SOUL_N01_CIRCULATION_ENABLED") == "true" && host == "127.0.0.1" && len(g.Secret) >= 32 {
		keys := map[string]string{"N01": key}
		for i := 2; i <= 6; i++ {
			origin := fmt.Sprintf("N0%d", i)
			keys[origin] = os.Getenv("SOUL_CIRCULATION_" + origin + "_N07_KEY")
		}
		if os.Getenv("SOUL_ORIGIN_CIRCULATION_V3_ENABLED") == "true" {
			for _, origin := range []string{"SARA", "CCRO", "JEV"} {
				keys[origin] = os.Getenv("SOUL_CIRCULATION_" + origin + "_N07_KEY")
			}
		}
		for origin, k := range keys {
			if origin == "N01" || len(k) < 32 || k == g.Secret || k == os.Getenv("SOUL_MESH_TOKEN") || k == os.Getenv("SOUL_N01_CIRCULATION_KEY") || k == os.Getenv("N07_APP_TOKEN") || k == os.Getenv("SOUL_LOGICAL_SARA_GATEWAY_KEY") || k == os.Getenv("SOUL_LOGICAL_CCRO_GATEWAY_KEY") || k == os.Getenv("SOUL_LOGICAL_JEV_GATEWAY_KEY") {
				continue
			}
			unique := true
			for peer, v := range keys {
				if peer != origin && v == k {
					unique = false
				}
			}
			if unique {
				var reviewer circulation.MatrixContextReviewer
				if origin == "CCRO" && engine != nil && os.Getenv("SOUL_MATRIX_LEARNING_CONTEXT_REVIEW_ENABLED") == "true" {
					reviewer, _ = circulation.NewMatrixContextReviewer(os.Getenv("SOUL_MATRIX_CONTEXT_CCRO_PIN"), os.Getenv("SOUL_MATRIX_CONTEXT_IDENTITY_REVIEW_SHA256"), engine.MatrixLearningReadback)
					if os.Getenv("SOUL_MATRIX_FOUNDATIONAL_ORDER_REVIEW_ENABLED") == "true" {
						extended, err := circulation.NewMatrixReviewerWithAbsorption(os.Getenv("SOUL_MATRIX_CONTEXT_CCRO_PIN"), os.Getenv("SOUL_MATRIX_CONTEXT_IDENTITY_REVIEW_SHA256"), os.Getenv("SOUL_MATRIX_FOUNDATIONAL_ORDER_SHA256"), os.Getenv("SOUL_MATRIX_ABSORPTION_SOURCE_SHA256"), os.Getenv("SOUL_MATRIX_ABSORPTION_PLAN_SHA256"), engine.MatrixLearningReadback)
						if err == nil {
							reviewer = extended
						}
					}
				}
				g.OriginCirculation[origin] = circulation.NewOriginReceiverWithMatrixReview(k, origin, time.Now, reviewer)
			}
		}
	}
	return g
}
func (g *HTTPGateway) ServeHTTP(w http.ResponseWriter, r *http.Request) { g.Handler(w, r) }
func (g *HTTPGateway) authenticated(envelope protocol.MeshEnvelope) error {
	if g.Secret != "" {
		return protocol.VerifyHMAC(envelope, g.Secret, time.Now())
	}
	if g.AllowUnauthenticatedLocal {
		return nil
	}
	return errors.New("Mesh HMAC secret is not configured")
}
func canonicalCapability(w canonicalWireEnvelope) string {
	if strings.TrimSpace(w.Capability) != "" {
		return strings.TrimSpace(w.Capability)
	}
	if w.Payload != nil {
		if v, ok := w.Payload["capability"].(string); ok {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
func canonicalKind(w canonicalWireEnvelope) string {
	if strings.TrimSpace(w.Kind) != "" {
		return strings.TrimSpace(w.Kind)
	}
	switch strings.TrimSpace(w.Type) {
	case "PING":
		return "request"
	case "TASK_RESULT":
		return "response"
	case "ERROR":
		return "error"
	default:
		return ""
	}
}
func canonicalID(w canonicalWireEnvelope) string {
	if strings.TrimSpace(w.ID) != "" {
		return strings.TrimSpace(w.ID)
	}
	return strings.TrimSpace(w.MessageID)
}
func normalizedMeshEnvelope(w canonicalWireEnvelope) protocol.MeshEnvelope {
	payload := w.Payload
	if payload == nil {
		payload = map[string]any{}
	}
	if w.Capability != "" {
		if _, exists := payload["capability"]; !exists {
			payload = cloneMap(payload)
			payload["capability"] = w.Capability
		}
	}
	return protocol.MeshEnvelope{Version: protocol.SoulMeshVersion, ContractVersion: w.ContractVersion, MessageID: canonicalID(w), Source: w.Source, Target: w.Target, Timestamp: w.Timestamp, Nonce: w.Nonce, CorrelationID: w.CorrelationID, Type: canonicalType(w), HMAC: w.HMAC, Payload: payload, Operation: w.Operation, Metadata: w.Metadata}
}
func canonicalType(w canonicalWireEnvelope) string {
	switch canonicalKind(w) {
	case "request":
		if strings.EqualFold(canonicalCapability(w), "mesh.ping") || strings.EqualFold(w.Type, "PING") {
			return "PING"
		}
		return "CAPABILITY_REQUEST"
	case "response":
		return "TASK_RESULT"
	case "error":
		return "ERROR"
	default:
		return ""
	}
}
func cloneMap(in map[string]any) map[string]any {
	out := make(map[string]any, len(in)+1)
	for k, v := range in {
		out[k] = v
	}
	return out
}
func canonicalN01Bytes(w canonicalWireEnvelope, nonce string) ([]byte, error) {
	transport := w.Transport
	if transport == nil && w.Meta != nil {
		transport = w.Meta["transport"]
	}
	canonical := struct {
		Protocol        string         `json:"protocol"`
		ContractVersion string         `json:"contractVersion"`
		ID              string         `json:"id"`
		CorrelationID   string         `json:"correlationId"`
		Source          string         `json:"source"`
		Target          string         `json:"target"`
		Kind            string         `json:"kind"`
		Capability      string         `json:"capability"`
		Payload         map[string]any `json:"payload"`
		Timestamp       int64          `json:"timestamp"`
		Transport       any            `json:"transport"`
		Meta            map[string]any `json:"meta"`
		Nonce           string         `json:"nonce"`
	}{Protocol: w.Protocol, ContractVersion: w.ContractVersion, ID: canonicalID(w), CorrelationID: w.CorrelationID, Source: w.Source, Target: w.Target, Kind: canonicalKind(w), Capability: canonicalCapability(w), Payload: w.Payload, Timestamp: w.Timestamp, Transport: transport, Meta: w.Meta, Nonce: nonce}
	return json.Marshal(canonical)
}
func acceptHeaderNonce(source, nonce string, now time.Time) bool {
	key := strings.TrimSpace(source) + "\x00" + strings.TrimSpace(nonce)
	if strings.TrimSpace(nonce) == "" || strings.TrimSpace(source) == "" {
		return false
	}
	headerNonceMu.Lock()
	defer headerNonceMu.Unlock()
	nowMS := now.UnixMilli()
	for k, expiry := range seenHeaderNonces {
		if expiry <= nowMS {
			delete(seenHeaderNonces, k)
		}
	}
	if _, exists := seenHeaderNonces[key]; exists {
		return false
	}
	seenHeaderNonces[key] = nowMS + headerNonceReplayWindowMs
	return true
}
func verifyN01HeaderHMAC(w canonicalWireEnvelope, r *http.Request, secret string) error {
	nonce := strings.TrimSpace(r.Header.Get("x-soul-mesh-nonce"))
	signature := strings.TrimSpace(r.Header.Get("x-soul-mesh-hmac"))
	if nonce == "" || signature == "" {
		return errors.New("Mesh header HMAC credentials are required")
	}
	if w.Nonce != "" && w.Nonce != nonce {
		return errors.New("Mesh nonce mismatch")
	}
	if w.Meta != nil {
		if metaNonce, ok := w.Meta["nonce"].(string); ok && strings.TrimSpace(metaNonce) != "" && strings.TrimSpace(metaNonce) != nonce {
			return errors.New("Mesh metadata nonce mismatch")
		}
	}
	unsigned, err := canonicalN01Bytes(w, nonce)
	if err != nil {
		return err
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(unsigned)
	expected := mac.Sum(nil)
	actual, err := hex.DecodeString(signature)
	if err != nil || len(actual) != len(expected) || !hmac.Equal(expected, actual) {
		return errors.New("Invalid Mesh header HMAC")
	}
	if !acceptHeaderNonce(w.Source, nonce, time.Now()) {
		return errors.New("Mesh replay detected")
	}
	return nil
}
func (g *HTTPGateway) authenticateWire(w canonicalWireEnvelope, r *http.Request, envelope protocol.MeshEnvelope) error {
	if g.Secret == "" {
		return g.authenticated(envelope)
	}
	if r.Header.Get("x-soul-mesh-hmac") != "" || r.Header.Get("x-soul-mesh-nonce") != "" {
		return verifyN01HeaderHMAC(w, r, g.Secret)
	}
	return g.authenticated(envelope)
}
func (g *HTTPGateway) respond(w http.ResponseWriter, status int, in protocol.MeshEnvelope, typ string, payload map[string]any) {
	kind := "response"
	if typ == "ERROR" {
		kind = "error"
	}
	capability := in.Capability()
	if capability == "" {
		if v, ok := in.Payload["capability"].(string); ok {
			capability = strings.TrimSpace(v)
		}
	}
	messageID := protocol.NewTraceID()
	timestamp := time.Now().UnixMilli()
	response := map[string]any{"protocol": "soul-mesh/1", "contractVersion": protocol.SoulMeshContractVersion, "id": messageID, "correlationId": in.CorrelationID, "source": "N07", "target": in.Source, "kind": kind, "capability": capability, "payload": payload, "timestamp": timestamp}
	if g.Secret != "" {
		legacy := protocol.MeshEnvelope{Version: protocol.SoulMeshVersion, ContractVersion: protocol.SoulMeshContractVersion, MessageID: messageID, Source: "N07", Target: in.Source, Timestamp: timestamp, Nonce: protocol.NewTraceID(), CorrelationID: in.CorrelationID, Type: typ, Payload: map[string]any{"capability": capability, "payload": payload}}
		if err := protocol.SignHMAC(&legacy, g.Secret); err != nil {
			writeMeshJSON(w, http.StatusInternalServerError, map[string]any{"error": "response signing failed"})
			return
		}
		response["nonce"] = legacy.Nonce
		response["hmac"] = legacy.HMAC
		w.Header().Set("x-soul-mesh-nonce", legacy.Nonce)
		w.Header().Set("x-soul-mesh-hmac", legacy.HMAC)
	}
	writeMeshJSON(w, status, response)
}
func (g *HTTPGateway) Handler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeMeshJSON(w, http.StatusMethodNotAllowed, map[string]any{"error": "POST required"})
		return
	}
	if g.Engine == nil {
		writeMeshJSON(w, http.StatusServiceUnavailable, map[string]any{"error": "N07 engine unavailable"})
		return
	}
	var wire canonicalWireEnvelope
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&wire); err != nil {
		writeMeshJSON(w, http.StatusBadRequest, map[string]any{"error": err.Error()})
		return
	}
	if wire.Nonce == "" {
		headerNonce := strings.TrimSpace(r.Header.Get("x-soul-mesh-nonce"))
		metaNonce := ""
		if wire.Meta != nil {
			if value, ok := wire.Meta["nonce"].(string); ok {
				metaNonce = strings.TrimSpace(value)
			}
		}
		if headerNonce != "" {
			wire.Nonce = headerNonce
		} else if metaNonce != "" {
			wire.Nonce = metaNonce
		}
	}
	if wire.Protocol == "" || wire.ContractVersion == "" || canonicalID(wire) == "" || wire.CorrelationID == "" || wire.Source == "" || wire.Target == "" || canonicalKind(wire) == "" || wire.Timestamp <= 0 {
		writeMeshJSON(w, http.StatusBadRequest, map[string]any{"error": "invalid canonical Mesh identity"})
		return
	}
	envelope := normalizedMeshEnvelope(wire)
	if err := envelope.Validate(); err != nil {
		writeMeshJSON(w, http.StatusBadRequest, gatewayError(envelope, err.Error()))
		return
	}
	if err := g.authenticateWire(wire, r, envelope); err != nil {
		g.respond(w, http.StatusUnauthorized, envelope, "ERROR", map[string]any{"error": "mesh authentication failed"})
		return
	}
	if envelope.Target != "N07" && envelope.Target != "BROADCAST" {
		g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "target is not N07"})
		return
	}
	capability := canonicalCapability(wire)
	if capability == "" {
		g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "capability is required"})
		return
	}
	if capability == circulation.Event || capability == circulation.Control {
		if wire.Protocol != "soul-mesh/1" || canonicalKind(wire) != "request" || !circulation.NativeOrigin(string(envelope.Source)) || envelope.Target != "N07" || len(g.Secret) < 32 || r.Header.Get("x-soul-mesh-hmac") == "" || r.Header.Get("x-soul-mesh-nonce") == "" || r.Header.Get("x-soul-correlation-id") != envelope.CorrelationID || time.Now().UnixMilli()-wire.Timestamp > 30000 || wire.Timestamp-time.Now().UnixMilli() > 30000 {
			g.respond(w, 403, envelope, "ERROR", map[string]any{"code": "CIRCULATION_MESH_AUTH_OR_IDENTITY_REQUIRED"})
			return
		}
		host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if os.Getenv("SOUL_N01_CIRCULATION_ENABLED") != "true" || host != "127.0.0.1" || net.ParseIP(remote) == nil || !net.ParseIP(remote).IsLoopback() {
			g.respond(w, 503, envelope, "ERROR", map[string]any{"code": "CIRCULATION_DISABLED"})
			return
		}
		origin, valid := circulation.ResolveOrigin(string(envelope.Source), wire.Payload, os.Getenv("SOUL_ORIGIN_CIRCULATION_V3_ENABLED") == "true")
		if !valid {
			g.respond(w, 403, envelope, "ERROR", map[string]any{"code": "CIRCULATION_IDENTITY"})
			return
		}
		logical, _ := wire.Payload["target"].(string)
		var payload map[string]any
		var err error
		status := 200
		switch logical {
		case "N07":
			receiver := g.N01Circulation
			if origin != "N01" {
				receiver = g.OriginCirculation[origin]
			}
			if receiver == nil {
				g.respond(w, 503, envelope, "ERROR", map[string]any{"code": "CIRCULATION_CONFIG_INVALID"})
				return
			}
			payload, err = receiver.Receive(r.Context(), capability, envelope.CorrelationID, wire.Payload)
			if err != nil {
				status = 422
				switch err.Error() {
				case "CIRCULATION_AUTH_REQUIRED":
					status = 403
				case "CIRCULATION_RATE_LIMIT", "CIRCULATION_CAPACITY":
					status = 429
				case "CIRCULATION_DUPLICATE":
					status = 409
				case "CIRCULATION_UNCONFIRMED":
					status = 502
				}
			}
		case "JEV":
			payload, status, err = circulation.ForwardJEVOrigin(r.Context(), os.Getenv("N07_JEV_CIRCULATION_URL"), origin, capability, envelope.CorrelationID, wire.Timestamp, wire.Payload)
		default:
			g.respond(w, 422, envelope, "ERROR", map[string]any{"code": "CIRCULATION_IDENTITY"})
			return
		}
		if err != nil {
			g.respond(w, status, envelope, "ERROR", map[string]any{"code": err.Error()})
			return
		}
		g.respond(w, 200, envelope, "TASK_RESULT", payload)
		return
	}
	if strings.HasPrefix(capability, "sara.ccro.") || capability == orchestrator.RayCapacityOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "FEDERATED_GOVERNANCE_AUTH_REQUIRED"})
			return
		}
	}
	if strings.HasPrefix(capability, "sara.continuity.") {
		g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "CONTINUITY_APP_AUTH_REQUIRED"})
		return
	}
	if canonicalKind(wire) == "request" && (wire.Type == "PING" || capability == "mesh.ping") {
		g.respond(w, http.StatusOK, envelope, "TASK_RESULT", map[string]any{"ok": true, "nucleus": "N07", "contractVersion": protocol.SoulMeshContractVersion})
		return
	}
	if canonicalKind(wire) == "request" && capability == "mesh.describe" {
		g.respond(w, http.StatusOK, envelope, "TASK_RESULT", map[string]any{"nucleus": "N07", "operations": g.Engine.Operations(), "transports": []string{"LOOPBACK_HTTP", "HTTP"}})
		return
	}
	var values []float64
	metadata := envelope.NestedMetadata()
	if metadata == nil {
		metadata = map[string]string{}
	}
	if strings.HasPrefix(capability, "sara.") {
		// SARA aceita payload estruturado; o protocolo N07 interno ainda usa []float64.
		// Mantemos ambos os contratos sem criar um segundo transporte.
		raw, err := json.Marshal(envelope.NestedPayload())
		if err != nil {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "invalid SARA payload"})
			return
		}
		metadata["sara_payload_json"] = string(raw)
		if strings.HasPrefix(capability, "sara.ccro.") {
			exact := envelope.NestedPayload()
			if wire.Capability != "" {
				exact = wire.Payload
			}
			if exact == nil {
				exact = map[string]any{}
			}
			raw, err = json.Marshal(exact)
			if err != nil || len(raw) > 262144 {
				g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "SARA_CCRO_PAYLOAD_BOUND"})
				return
			}
			metadata["sara_ccro_json"] = string(raw)
		}
		if payloadMap := envelope.NestedPayload(); payloadMap != nil {
			if v, ok := payloadMap["input"].(string); ok {
				metadata["sara_input"] = v
			}
			if v, ok := payloadMap["cycle_id"].(string); ok {
				metadata["sara_cycle_id"] = v
			}
		}
	} else if capability == orchestrator.AgentProfileCatalogOperation || capability == orchestrator.AgentProfileResolveOperation || capability == orchestrator.AgentProfileAffinityOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "PROFILE_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 16384 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "PROFILE_INPUT_BOUND"})
			return
		}
		metadata["agent_profile_json"] = string(raw)
	} else if capability == orchestrator.TrainingPermitOperation {
		host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if os.Getenv("SOUL_TRAINING_PERMIT_FIXTURE_ONLY") != "true" || host != "127.0.0.1" || net.ParseIP(remote) == nil || !net.ParseIP(remote).IsLoopback() || envelope.Source != "N06" || envelope.Target != "N07" || len(g.Secret) < 32 || wire.Protocol != "soul-mesh/1" || wire.Kind != "request" || r.Header.Get("x-soul-mesh-hmac") == "" || r.Header.Get("x-soul-correlation-id") != envelope.CorrelationID {
			g.respond(w, 403, envelope, "ERROR", map[string]any{"error": "TRAINING_MESH_OWNER_REQUIRED"})
			return
		}
		raw, err := json.Marshal(wire.Payload)
		if err != nil || len(raw) > 4096 {
			g.respond(w, 400, envelope, "ERROR", map[string]any{"error": "TRAINING_REQUEST_BOUND"})
			return
		}
		metadata["training_permit_json"] = string(raw)
	} else if envelope.Source == "N06" && (capability == "neural.learn" || capability == "neural.learn@1.0.0") {
		// The handler verifies the dedicated N06 pair proof and consumes the
		// permit atomically. Never trust caller-supplied metadata as a proof.
		host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		if os.Getenv("SOUL_TRAINING_PERMIT_FIXTURE_ONLY") != "true" || host != "127.0.0.1" || net.ParseIP(remote) == nil || !net.ParseIP(remote).IsLoopback() || envelope.Target != "N07" || len(g.Secret) < 32 || wire.Protocol != "soul-mesh/1" || wire.Kind != "request" || r.Header.Get("x-soul-mesh-hmac") == "" || r.Header.Get("x-soul-correlation-id") != envelope.CorrelationID || len(wire.Payload) != 4 {
			g.respond(w, 403, envelope, "ERROR", map[string]any{"error": "TRAINING_PERMIT_REQUIRED"})
			return
		}
		for _, k := range []string{"training_permit_token", "training_permit_proof", "training_purpose"} {
			v, ok := wire.Payload[k].(string)
			if !ok || len(v) > 128 {
				g.respond(w, 403, envelope, "ERROR", map[string]any{"error": "TRAINING_PERMIT_REQUIRED"})
				return
			}
			metadata[k] = v
		}
		var err error
		values, err = payloadValues(wire.Payload)
		if err != nil {
			g.respond(w, 400, envelope, "ERROR", map[string]any{"error": "TRAINING_VECTOR_INVALID"})
			return
		}
	} else if capability == orchestrator.MatrixRoleProofOperation {
		host, _, _ := net.SplitHostPort(os.Getenv("N07_HTTP_ADDR"))
		remote, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(remote)
		if os.Getenv("N07_MATRIX_ROLE_PROOF_ENABLED") != "true" || os.Getenv("N07_MATRIX_ROLE_PROOF_FIXTURE_ONLY") != "true" || host != "127.0.0.1" || ip == nil || !ip.IsLoopback() || len(g.Secret) < 32 || wire.Protocol != "soul-mesh/1" || wire.Kind != "request" || wire.Capability != orchestrator.MatrixRoleProofOperation || envelope.Source != "N01" || envelope.Target != "N07" || r.Header.Get("x-soul-mesh-hmac") == "" || r.Header.Get("x-soul-mesh-nonce") == "" || r.Header.Get("x-soul-correlation-id") != envelope.CorrelationID {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "MATRIX_FIXTURE_MESH_AUTH_REQUIRED"})
			return
		}
		raw, err := json.Marshal(wire.Payload)
		if err != nil || len(raw) > 1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "MATRIX_FIXTURE_INPUT_BOUND"})
			return
		}
		metadata["matrix_role_proof_json"] = string(raw)
	} else if capability == orchestrator.ECCLineageOperation {
		if delta := time.Now().UnixMilli() - wire.Timestamp; len(g.Secret) < 32 || wire.Protocol != "soul-mesh/1" || canonicalKind(wire) != "request" || envelope.Target != "N07" || delta > 30000 || delta < -30000 {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "ECC_LINEAGE_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 256*1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "ECC_LINEAGE_INPUT_BOUND"})
			return
		}
		metadata["ecc_lineage_json"] = string(raw)
	} else if capability == orchestrator.RufloRegistryAuditOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "RUFLO_REGISTRY_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "RUFLO_REGISTRY_INPUT_BOUND"})
			return
		}
		metadata["ruflo_registry_json"] = string(raw)
	} else if capability == orchestrator.LocalCrewReceiptAuditOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "CREW_RECEIPT_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "CREW_RECEIPT_INPUT_BOUND"})
			return
		}
		metadata["crew_receipt_json"] = string(raw)
	} else if capability == orchestrator.LocalAgentFruitOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "LOCAL_AGENT_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "LOCAL_AGENT_INPUT_BOUND"})
			return
		}
		metadata["local_agent_json"] = string(raw)
	} else if capability == orchestrator.SmolMetricsOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "SMOL_METRICS_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 32768 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "SMOL_METRICS_INPUT_BOUND"})
			return
		}
		metadata["smol_metrics_json"] = string(raw)
	} else if capability == orchestrator.AgentScopeChunkOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "AGENTSCOPE_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 32768 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "AGENTSCOPE_INPUT_BOUND"})
			return
		}
		metadata["agentscope_chunk_json"] = string(raw)
	} else if capability == orchestrator.LettaArchiveOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "LETTA_ARCHIVE_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 32768 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "LETTA_ARCHIVE_INPUT_BOUND"})
			return
		}
		metadata["letta_archive_json"] = string(raw)
	} else if capability == orchestrator.VLLMRepetitionOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "VLLM_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 65536 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "VLLM_INPUT_BOUND"})
			return
		}
		metadata["vllm_repetition_json"] = string(raw)
	} else if capability == orchestrator.SwarmReadinessOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "SWARM_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 65536 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "SWARM_INPUT_BOUND"})
			return
		}
		metadata["swarm_readiness_json"] = string(raw)
	} else if capability == orchestrator.PrimeGuardOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "PRIME_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 16384 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "PRIME_INPUT_BOUND"})
			return
		}
		metadata["prime_guard_json"] = string(raw)
	} else if capability == orchestrator.CUDAOxideLayoutOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "CUDA_OXIDE_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 262144 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "CUDA_OXIDE_INPUT_BOUND"})
			return
		}
		metadata["cuda_layout_json"] = string(raw)
	} else if capability == orchestrator.SGLangPrefixOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "SGLANG_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 131072 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "SGLANG_INPUT_BOUND"})
			return
		}
		metadata["sglang_prefix_json"] = string(raw)
	} else if capability == orchestrator.MegatronBatchOperation {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "MEGATRON_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 262144 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "MEGATRON_INPUT_BOUND"})
			return
		}
		metadata["megatron_batch_json"] = string(raw)
	} else if capability == "mesh.peer.performance.audit@1.0.0" {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "HIVEMIND_MESH_AUTH_REQUIRED"})
			return
		}
		values = []float64{}
	} else if capability == orchestrator.RayCapacityOperation {
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 65536 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "RAY_INPUT_BOUND"})
			return
		}
		metadata["ray_capacity_json"] = string(raw)
	} else if capability == "jev.guardrail.validate@1.0.0" || capability == "jev.catalog.describe@1.0.0" {
		if len(g.Secret) < 32 || canonicalKind(wire) != "request" || envelope.Target != "N07" {
			g.respond(w, http.StatusForbidden, envelope, "ERROR", map[string]any{"error": "JEV_MESH_AUTH_REQUIRED"})
			return
		}
		exact := envelope.NestedPayload()
		if wire.Capability != "" {
			exact = wire.Payload
		}
		raw, err := json.Marshal(exact)
		if err != nil || len(raw) > 256*1024 {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": "JEV_GUARDRAIL_INPUT_BOUND"})
			return
		}
		metadata["jev_contract_json"] = string(raw)
	} else if structuredMeshCapability(capability) {
		if err := copyStructuredCapabilityMetadata(metadata, capability, envelope.NestedPayload()); err != nil {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": err.Error()})
			return
		}
		if strings.HasPrefix(capability, "mesh.supergpu.execute") {
			var err error
			values, err = payloadValues(envelope.NestedPayload())
			if err != nil {
				g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": err.Error()})
				return
			}
		} else {
			values = []float64{}
		}
	} else {
		var err error
		values, err = payloadValues(envelope.NestedPayload())
		if err != nil {
			g.respond(w, http.StatusBadRequest, envelope, "ERROR", map[string]any{"error": err.Error()})
			return
		}
	}
	metadata["mesh_contract_version"] = envelope.ContractVersion
	metadata["mesh_transport"] = "HTTP"
	metadata["mesh_source"] = envelope.Source
	metadata["mesh_target"] = envelope.Target
	traceID := envelope.CorrelationID
	if envelope.Metadata != nil && strings.TrimSpace(envelope.Metadata["trace_id"]) != "" {
		traceID = envelope.Metadata["trace_id"]
	}
	if envelope.Source == "N06" && (capability == "neural.learn" || capability == "neural.learn@1.0.0" || capability == orchestrator.TrainingPermitOperation) {
		traceID = envelope.CorrelationID
	}
	message := protocol.NewMessage(envelope.Source, "N07", "command", capability, values)
	message.TraceID = traceID
	message.CorrelationID = envelope.CorrelationID
	message.Deadline = meshDeadline(envelope)
	message.Metadata = metadata
	result, err := g.Engine.Submit(r.Context(), message)
	status := http.StatusOK
	if err != nil {
		status = http.StatusBadRequest
	}
	payload := map[string]any{"values": result.Payload, "status": result.Status, "metadata": result.Metadata}
	if result.Error != "" {
		payload["error"] = result.Error
	}
	g.respond(w, status, envelope, "TASK_RESULT", payload)
}
func structuredMeshCapability(capability string) bool {
	capability = strings.TrimSpace(capability)
	return strings.HasPrefix(capability, "cooperation.") ||
		strings.HasPrefix(capability, "mesh.supergpu.") ||
		strings.HasPrefix(capability, "superagi.fabric.")
}

func copyStructuredCapabilityMetadata(metadata map[string]string, capability string, payload map[string]any) error {
	if metadata == nil {
		return errors.New("metadata is required")
	}
	capability = strings.TrimSpace(capability)
	if capability == "" {
		return errors.New("capability is required")
	}
	if capability != "cooperation.health@1.0.0" && payload == nil {
		return errors.New("structured cooperative payload is required")
	}
	if payload == nil {
		payload = map[string]any{}
	}
	switch capability {
	case "mesh.supergpu.execute@1.0.0", "mesh.supergpu.execute":
		return copySuperGPUMetadata(metadata, payload, true)
	case "mesh.supergpu.parallel@1.0.0", "mesh.supergpu.parallel":
		return copySuperGPUMetadata(metadata, payload, false)
	case "superagi.fabric.execute@1.0.0", "superagi.fabric.execute":
		return copySuperAGIFabricMetadata(metadata, payload)
	case "superagi.fabric.describe@1.0.0", "superagi.fabric.describe":
		return nil
	case "cooperation.handshake", "cooperation.handshake@1.0.0":
		target, ok := payload["target"].(string)
		if !ok || strings.TrimSpace(target) == "" {
			return errors.New("cooperation handshake target is required")
		}
		metadata["target"] = strings.TrimSpace(target)
		if required, ok := payload["required_capability"].(string); ok {
			metadata["capability"] = strings.TrimSpace(required)
		}
	case "cooperation.exchange", "cooperation.exchange@1.0.0":
		target, ok := payload["target"].(string)
		if !ok || strings.TrimSpace(target) == "" {
			return errors.New("cooperation exchange target is required")
		}
		targetCapability, ok := payload["capability"].(string)
		if !ok || strings.TrimSpace(targetCapability) == "" {
			return errors.New("cooperation exchange capability is required")
		}
		nested, ok := payload["payload"]
		if !ok {
			return errors.New("cooperation exchange payload is required")
		}
		encoded, err := json.Marshal(nested)
		if err != nil {
			return fmt.Errorf("cooperation exchange payload encode: %w", err)
		}
		metadata["target"] = strings.TrimSpace(target)
		metadata["capability"] = strings.TrimSpace(targetCapability)
		metadata["payload"] = string(encoded)
	case "cooperation.health", "cooperation.health@1.0.0":
		metadata["cooperation_mode"] = "canonical-mesh"
	default:
		return errors.New("unsupported structured cooperation capability: " + capability)
	}
	return nil
}

func copySuperGPUMetadata(metadata map[string]string, payload map[string]any, single bool) error {
	if payload == nil {
		return errors.New("supergpu payload is required")
	}
	if raw, ok := payload["metadata"].(map[string]any); ok {
		for key, value := range raw {
			switch v := value.(type) {
			case string:
				if strings.TrimSpace(v) != "" {
					metadata[key] = strings.TrimSpace(v)
				}
			case bool:
				metadata[key] = strconv.FormatBool(v)
			case float64:
				metadata[key] = strconv.FormatFloat(v, 'f', -1, 64)
			}
		}
	}
	if single {
		if _, ok := payload["values"]; !ok {
			return errors.New("payload.values is required for supergpu execute")
		}
	} else {
		inputs, ok := payload["inputs"]
		if !ok {
			return errors.New("payload.inputs is required for supergpu parallel")
		}
		raw, err := json.Marshal(inputs)
		if err != nil {
			return fmt.Errorf("supergpu inputs encode: %w", err)
		}
		metadata["inputs_json"] = string(raw)
	}
	return nil
}

func copySuperAGIFabricMetadata(metadata map[string]string, payload map[string]any) error {
	if payload == nil {
		return errors.New("superagi fabric payload is required")
	}
	if raw, ok := payload["metadata"].(map[string]any); ok {
		for key, value := range raw {
			if v, ok := value.(string); ok {
				metadata[key] = strings.TrimSpace(v)
			} else if b, ok := value.(bool); ok {
				metadata[key] = strconv.FormatBool(b)
			}
		}
	}
	if roles, ok := payload["roles"]; ok {
		raw, err := json.Marshal(roles)
		if err != nil {
			return fmt.Errorf("roles encode: %w", err)
		}
		metadata["roles"] = string(raw)
	}
	if values, ok := payload["compute_values"]; ok {
		raw, err := json.Marshal(values)
		if err != nil {
			return fmt.Errorf("compute values encode: %w", err)
		}
		metadata["compute_values_json"] = string(raw)
	}
	if provider, ok := payload["agent_provider"].(string); ok {
		metadata["agent_provider"] = strings.TrimSpace(provider)
	}
	if goal, ok := payload["goal"].(string); ok {
		metadata["goal"] = strings.TrimSpace(goal)
	}
	return nil
}

func meshDeadline(envelope protocol.MeshEnvelope) time.Time {
	if envelope.TTL == nil || *envelope.TTL <= 0 {
		return time.Time{}
	}
	return time.UnixMilli(envelope.Timestamp + *envelope.TTL)
}
func payloadValues(payload map[string]any) ([]float64, error) {
	if payload == nil {
		return nil, errors.New("payload.values is required")
	}
	v, ok := payload["values"]
	if !ok {
		return nil, errors.New("payload.values is required")
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	var values []float64
	if err := json.Unmarshal(encoded, &values); err != nil {
		return nil, errors.New("payload.values must be an array of numbers")
	}
	return values, nil
}
func gatewayError(in protocol.MeshEnvelope, message string) map[string]any {
	return map[string]any{"protocol": "soul-mesh/1", "contractVersion": protocol.SoulMeshContractVersion, "id": protocol.NewTraceID(), "correlationId": in.CorrelationID, "source": "N07", "target": in.Source, "kind": "error", "capability": in.Capability(), "payload": map[string]any{"error": message}, "timestamp": time.Now().UnixMilli()}
}
func writeMeshJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
