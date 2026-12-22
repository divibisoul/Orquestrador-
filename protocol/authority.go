package protocol

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

const PeerAuthorityAttestationWindow = 120 * time.Second

// PeerAuthorityAttestation is an N07-signed assertion that the ingress
// verifier authenticated one peer and authorized one exact target/capability.
type PeerAuthorityAttestation struct {
	Source           string `json:"source"`
	Target           string `json:"target"`
	Capability       string `json:"capability"`
	AuthorizationRef string `json:"authorization_ref"`
	Method           string `json:"method"`
	CorrelationID    string `json:"correlation_id"`
	Timestamp        int64  `json:"timestamp"`
	Nonce            string `json:"nonce"`
}

func SignPeerAuthorityAttestation(attestation PeerAuthorityAttestation, secret string) (string, error) {
	if err := validatePeerAuthorityAttestation(attestation); err != nil {
		return "", err
	}
	if len(strings.TrimSpace(secret)) < 32 {
		return "", errors.New("authority attestation secret must contain at least 32 characters")
	}
	payload, err := json.Marshal(attestation)
	if err != nil {
		return "", errors.New("authority attestation serialization failed")
	}
	mac := hmac.New(sha256.New, []byte(strings.TrimSpace(secret)))
	_, _ = mac.Write(payload)
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func VerifyPeerAuthorityAttestation(attestation PeerAuthorityAttestation, secret, signature string, now time.Time) error {
	if err := validatePeerAuthorityAttestation(attestation); err != nil {
		return err
	}
	secret = strings.TrimSpace(secret)
	if len(secret) < 32 {
		return errors.New("authority attestation secret is not configured")
	}
	if strings.TrimSpace(signature) == "" {
		return errors.New("authority attestation signature is missing")
	}
	delta := now.UnixMilli() - attestation.Timestamp
	if delta < 0 {
		delta = -delta
	}
	if delta > PeerAuthorityAttestationWindow.Milliseconds() {
		return errors.New("authority attestation is outside the validity window")
	}
	provided, err := hex.DecodeString(strings.TrimSpace(signature))
	if err != nil {
		return errors.New("authority attestation signature is invalid")
	}
	payload, err := json.Marshal(attestation)
	if err != nil {
		return errors.New("authority attestation serialization failed")
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	if !hmac.Equal(provided, mac.Sum(nil)) {
		return errors.New("authority attestation signature mismatch")
	}
	return nil
}

func validatePeerAuthorityAttestation(attestation PeerAuthorityAttestation) error {
	if strings.TrimSpace(attestation.Source) == "" ||
		strings.TrimSpace(attestation.Target) == "" ||
		strings.TrimSpace(attestation.Capability) == "" ||
		strings.TrimSpace(attestation.AuthorizationRef) == "" ||
		strings.TrimSpace(attestation.Method) == "" ||
		strings.TrimSpace(attestation.CorrelationID) == "" ||
		strings.TrimSpace(attestation.Nonce) == "" ||
		attestation.Timestamp <= 0 {
		return errors.New("authority attestation fields are incomplete")
	}
	return nil
}
