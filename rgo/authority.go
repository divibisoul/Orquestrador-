package rgo

import (
	"errors"
	"strings"

	"github.com/divibisoul/Orquestrador-/protocol"
)

// requireVerifiedMeshAuthority prevents direct Engine callers from bypassing
// the ingress verifier for RGO operations.
func requireVerifiedMeshAuthority(message protocol.Message) error {
	source := strings.TrimSpace(message.Metadata["authenticated_source"])
	target := strings.TrimSpace(message.Metadata["authenticated_target"])
	capability := strings.TrimSpace(message.Metadata["authorized_capability"])
	authorizationRef := strings.TrimSpace(message.Metadata["authorization_ref"])
	if source == "" || source != strings.TrimSpace(message.Source) ||
		target != "N07" || capability != strings.TrimSpace(message.Operation) ||
		authorizationRef == "" {
		return errors.New("RGO_PEER_AUTHORITY_NOT_VERIFIED")
	}
	return nil
}
