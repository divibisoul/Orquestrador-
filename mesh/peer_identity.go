package mesh

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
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
	ID                    string
	Target                string
	Capability            string
	AuthorizationRef      string
	Method                string
	ResponseSigningSecret string
}

type PeerIdentityProof struct {
	Source        string
	Target        string
	Capability    string
	SignedPayload []byte
	Signature     string
	Nonce         string
	Timestamp     int64
}

type PeerIdentityVerifier interface {
	Verify(proof PeerIdentityProof) (AuthenticatedPeer, error)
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
		credential.HMACSecret = strings.TrimSpace(credential.HMACSecret)
		credential.AuthorizationRef = strings.TrimSpace(credential.AuthorizationRef)
		if peerID == "" || len(credential.HMACSecret) < 32 ||
			!validPolicyList(credential.AllowedTargets) ||
			!validPolicyList(credential.AllowedCapabilities) ||
			credential.AuthorizationRef == "" {
			return nil, errors.New("peer credential is incomplete")
		}
		if _, exists := validated[peerID]; exists {
			return nil, errors.New("peer identity is duplicated")
		}
		credential.AllowedTargets = normalizePolicyList(credential.AllowedTargets)
		credential.AllowedCapabilities = normalizePolicyList(credential.AllowedCapabilities)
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

func (v *HMACPeerIdentityVerifier) Verify(proof PeerIdentityProof) (AuthenticatedPeer, error) {
	if v == nil {
		return AuthenticatedPeer{}, errors.New("peer identity verifier is unavailable")
	}
	peerID := strings.TrimSpace(proof.Source)
	target := strings.TrimSpace(proof.Target)
	capability := strings.TrimSpace(proof.Capability)
	if peerID == "" || target == "" || capability == "" ||
		len(proof.SignedPayload) == 0 || strings.TrimSpace(proof.Nonce) == "" ||
		proof.Timestamp <= 0 {
		return AuthenticatedPeer{}, errors.New("peer identity proof is incomplete")
	}
	var signed struct {
		Source      string `json:"source"`
		Target      string `json:"target"`
		Capability  string `json:"capability"`
		Timestamp   int64  `json:"timestamp"`
		Nonce       string `json:"nonce"`
	}
	if err := json.Unmarshal(proof.SignedPayload, &signed); err != nil ||
		signed.Source != peerID || signed.Target != target ||
		!strings.EqualFold(strings.TrimSpace(signed.Capability), capability) ||
		signed.Timestamp != proof.Timestamp || signed.Nonce != proof.Nonce {
		return AuthenticatedPeer{}, errors.New("peer identity fields do not match signed payload")
	}
	delta := time.Now().UnixMilli() - proof.Timestamp
	if delta < 0 {
		delta = -delta
	}
	if delta > 30000 {
		return AuthenticatedPeer{}, errors.New("peer identity timestamp outside accepted clock skew")
	}
	credential, ok := v.peers[peerID]
	if !ok {
		return AuthenticatedPeer{}, errors.New("peer identity is not configured")
	}
	provided, err := hex.DecodeString(strings.TrimSpace(proof.Signature))
	if err != nil || len(provided) != sha256.Size {
		return AuthenticatedPeer{}, errors.New("peer identity signature is invalid")
	}
	mac := hmac.New(sha256.New, []byte(credential.HMACSecret))
	_, _ = mac.Write(proof.SignedPayload)
	if !hmac.Equal(mac.Sum(nil), provided) {
		return AuthenticatedPeer{}, errors.New("peer identity signature mismatch")
	}
	if !containsFold(credential.AllowedTargets, target) {
		return AuthenticatedPeer{}, errors.New("peer target is not authorized")
	}
	if !containsFold(credential.AllowedCapabilities, capability) {
		return AuthenticatedPeer{}, errors.New("peer capability is not authorized")
	}
	return AuthenticatedPeer{
		ID: peerID, Target: target, Capability: capability,
		AuthorizationRef:      strings.TrimSpace(credential.AuthorizationRef),
		Method:                "PER_PEER_HMAC_SHA256",
		ResponseSigningSecret: credential.HMACSecret,
	}, nil
}

func validPolicyList(values []string) bool {
	if len(values) == 0 {
		return false
	}
	seen := map[string]struct{}{}
	for _, value := range values {
		value = strings.ToLower(strings.TrimSpace(value))
		if value == "" || value == "*" {
			return false
		}
		if _, exists := seen[value]; exists {
			return false
		}
		seen[value] = struct{}{}
	}
	return true
}

func normalizePolicyList(values []string) []string {
	normalized := make([]string, 0, len(values))
	for _, value := range values {
		normalized = append(normalized, strings.TrimSpace(value))
	}
	return normalized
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
