package rgo

import (
	"errors"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/divibisoul/Orquestrador-/protocol"
)

// requireVerifiedMeshAuthority prevents direct Engine callers from bypassing
// the ingress verifier for RGO operations.
func requireVerifiedMeshAuthority(message protocol.Message) error {
	source := strings.TrimSpace(message.Metadata["authenticated_source"])
	target := strings.TrimSpace(message.Metadata["authenticated_target"])
	capability := strings.TrimSpace(message.Metadata["authorized_capability"])
	authorizationRef := strings.TrimSpace(message.Metadata["authorization_ref"])
	method := strings.TrimSpace(message.Metadata["peer_identity_method"])
	timestamp, parseErr := strconv.ParseInt(strings.TrimSpace(message.Metadata["mesh_timestamp"]), 10, 64)
	attestation := protocol.PeerAuthorityAttestation{
		Source:           source,
		Target:           target,
		Capability:       capability,
		AuthorizationRef: authorizationRef,
		Method:           method,
		CorrelationID:    message.CorrelationID,
		Timestamp:        timestamp,
		Nonce:            strings.TrimSpace(message.Metadata["mesh_nonce"]),
	}
	secret := strings.TrimSpace(os.Getenv("N07_MESH_AUTHORITY_ATTESTATION_SECRET"))
	signature := strings.TrimSpace(message.Metadata["peer_authority_attestation"])
	if source == "" || source != strings.TrimSpace(message.Source) ||
		target != "N07" || capability != strings.TrimSpace(message.Operation) ||
		authorizationRef == "" || method == "" || parseErr != nil ||
		strings.TrimSpace(message.Metadata["correlation_id"]) != message.CorrelationID {
		return errors.New("RGO_PEER_AUTHORITY_NOT_VERIFIED")
	}
	if err := protocol.VerifyPeerAuthorityAttestation(attestation, secret, signature, time.Now()); err != nil {
		return errors.New("RGO_PEER_AUTHORITY_NOT_VERIFIED")
	}
	return nil
}
