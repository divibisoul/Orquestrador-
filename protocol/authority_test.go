package protocol

import (
	"testing"
	"time"
)

func validPeerAuthorityAttestation(now time.Time) PeerAuthorityAttestation {
	return PeerAuthorityAttestation{
		Source: "N02", Target: "N07", Capability: "rgo.finding.ingest",
		AuthorizationRef: "AUTHZ-N02-RGO", Method: "PER_PEER_HMAC_SHA256",
		CorrelationID: "correlation-001", Timestamp: now.UnixMilli(), Nonce: "nonce-001",
	}
}

func TestPeerAuthorityAttestationRoundTrip(t *testing.T) {
	now := time.Now()
	secret := "test-n07-authority-attestation-secret-over-32-bytes"
	attestation := validPeerAuthorityAttestation(now)
	signature, err := SignPeerAuthorityAttestation(attestation, secret)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPeerAuthorityAttestation(attestation, secret, signature, now); err != nil {
		t.Fatal(err)
	}
}

func TestPeerAuthorityAttestationRejectsTampering(t *testing.T) {
	now := time.Now()
	secret := "test-n07-authority-attestation-secret-over-32-bytes"
	attestation := validPeerAuthorityAttestation(now)
	signature, err := SignPeerAuthorityAttestation(attestation, secret)
	if err != nil {
		t.Fatal(err)
	}
	attestation.Capability = "rgo.trinity.process@1.0.0"
	if err := VerifyPeerAuthorityAttestation(attestation, secret, signature, now); err == nil {
		t.Fatal("tampered capability must invalidate the attestation")
	}
}

func TestPeerAuthorityAttestationRejectsExpiredAndShortSecret(t *testing.T) {
	now := time.Now()
	secret := "test-n07-authority-attestation-secret-over-32-bytes"
	attestation := validPeerAuthorityAttestation(now.Add(-3 * time.Minute))
	signature, err := SignPeerAuthorityAttestation(attestation, secret)
	if err != nil {
		t.Fatal(err)
	}
	if err := VerifyPeerAuthorityAttestation(attestation, secret, signature, now); err == nil {
		t.Fatal("expired attestation must be rejected")
	}
	if _, err := SignPeerAuthorityAttestation(validPeerAuthorityAttestation(now), "short"); err == nil {
		t.Fatal("short attestation secret must be rejected")
	}
}
