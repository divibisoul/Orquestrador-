package mesh

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

// PeerCredential binds one Mesh source identity to a dedicated HMAC key and
// an explicit target/capability allowlist. Never reuse one key across peers.
type PeerCredential struct {
	HMACSecret          string   `json:"hmac_secret"`
	AllowedTargets      []string `json:"allowed_targets"`
	AllowedCapabilities []string `json:"allowed_capabilities"`
	AuthorizationRef    string   `json:"authorization_ref"`
}

type AuthenticatedPeer struct {
	ID               string
	Target           string
	Capability       string
	AuthorizationRef string
	Method           string
}

type PeerIdentityVerifier interface {
	Verify(source, target, capability string, envelope protocol.MeshEnvelope) (AuthenticatedPeer, error)
}

type HMACPeerIdentityVerifier struct {
	peers map[string]PeerCredential
}

func NewHMACPeerIdentityVerifier(peers map[string]PeerCredential) (*HMACPeerIdentityVerifier, error) {
	if len(peers) == 0 {
		return nil, errors.New("peer credential registry is empty")
	}
	validated := make(map[string]PeerCredential, len(peers))
	for peerID, credential := range peers {
		peerID = strings.TrimSpace(peerID)
		if peerID == "" || len(credential.HMACSecret) < 32 ||
			len(credential.AllowedTargets) == 0 ||
			len(credential.AllowedCapabilities) == 0 ||
			strings.TrimSpace(credential.AuthorizationRef) == "" {
			return nil, errors.New("peer credential is incomplete")
		}
		validated[peerID] = credential
	}
	return &HMACPeerIdentityVerifier{peers: validated}, nil
}

func NewHMACPeerIdentityVerifierFromEnv() (*HMACPeerIdentityVerifier, error) {
	raw := strings.TrimSpace(os.Getenv("SOUL_MESH_PEER_KEYS_JSON"))
	if raw == "" {
		return nil, nil
	}
	var peers map[string]PeerCredential
	if err := json.Unmarshal([]byte(raw), &peers); err != nil {
		return nil, errors.New("SOUL_MESH_PEER_KEYS_JSON is invalid")
	}
	return NewHMACPeerIdentityVerifier(peers)
}

func (v *HMACPeerIdentityVerifier) Verify(source, target, capability string, envelope protocol.MeshEnvelope) (AuthenticatedPeer, error) {
	if v == nil {
		return AuthenticatedPeer{}, errors.New("peer identity verifier is unavailable")
	}
	peerID := strings.TrimSpace(source)
	credential, ok := v.peers[peerID]
	if !ok {
		return AuthenticatedPeer{}, errors.New("peer identity is not configured")
	}
	if err := protocol.VerifyHMAC(envelope, credential.HMACSecret, time.Now()); err != nil {
		return AuthenticatedPeer{}, errors.New("peer identity signature is invalid")
	}
	target = strings.TrimSpace(target)
	if !containsFold(credential.AllowedTargets, target) {
		return AuthenticatedPeer{}, errors.New("peer target is not authorized")
	}
	capability = strings.TrimSpace(capability)
	if !containsFold(credential.AllowedCapabilities, capability) {
		return AuthenticatedPeer{}, errors.New("peer capability is not authorized")
	}
	return AuthenticatedPeer{
		ID: peerID, Target: target, Capability: capability,
		AuthorizationRef: strings.TrimSpace(credential.AuthorizationRef),
		Method: "PER_PEER_HMAC_SHA256",
	}, nil
}

func containsFold(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(strings.TrimSpace(value), strings.TrimSpace(target)) {
			return true
		}
	}
	return false
}

func requiresPeerIdentity(capability string) bool {
	capability = strings.ToLower(strings.TrimSpace(capability))
	return strings.HasPrefix(capability, "rgo.") || strings.HasPrefix(capability, "ccro.")
}
