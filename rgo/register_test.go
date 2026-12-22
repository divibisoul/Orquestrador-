package rgo

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	"github.com/divibisoul/Orquestrador-/neural"
	"github.com/divibisoul/Orquestrador-/orchestrator"
	"github.com/divibisoul/Orquestrador-/prefrontal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
)

type fakeSink struct{ called bool }

func (f *fakeSink) RGOIngest(_ context.Context, env Envelope) (map[string]any, error) {
	f.called = true
	return map[string]any{"finding_id": env.FindingID, "dual": env.Dual.Status}, nil
}

func verifiedAuthorityMetadata(t *testing.T, source, target, capability, correlationID string) map[string]string {
	t.Helper()
	secret := "test-n07-authority-attestation-secret-over-32-bytes"
	t.Setenv("N07_MESH_AUTHORITY_ATTESTATION_SECRET", secret)
	timestamp := time.Now().UnixMilli()
	nonce := "nonce-" + correlationID
	authorizationRef := "AUTHZ-" + source + "-RGO"
	attestation := protocol.PeerAuthorityAttestation{
		Source: source, Target: target, Capability: capability,
		AuthorizationRef: authorizationRef, Method: "PER_PEER_HMAC_SHA256",
		CorrelationID: correlationID, Timestamp: timestamp, Nonce: nonce,
	}
	signature, err := protocol.SignPeerAuthorityAttestation(attestation, secret)
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"authenticated_source":       source,
		"authenticated_target":       target,
		"authorized_capability":      capability,
		"authorization_ref":          authorizationRef,
		"peer_identity_method":       "PER_PEER_HMAC_SHA256",
		"correlation_id":             correlationID,
		"mesh_timestamp":             strconv.FormatInt(timestamp, 10),
		"mesh_nonce":                 nonce,
		"peer_authority_attestation": signature,
	}
}

func TestRegisterOperationExecutesRealEnginePath(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}

	sink := &fakeSink{}
	if err := RegisterOperation(e, sink); err != nil {
		t.Fatal(err)
	}

	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	metadata := verifiedAuthorityMetadata(t, "N07", "N07", "rgo.ingest@1.0.0", "rgo-ingest-correlation")
	metadata["rgo_envelope_json"] = string(raw)
	result, err := e.Execute(context.Background(), "rgo.ingest@1.0.0", []float64{0}, metadata)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || !sink.called {
		t.Fatalf("RGO execution failed: %#v", result)
	}
}

func TestRegisterOperationSupportsLegacyFindingAlias(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	sink := &fakeSink{}
	if err := RegisterOperation(e, sink); err != nil {
		t.Fatal(err)
	}
	foundAlias := false
	for _, operation := range e.Operations() {
		if operation == "rgo.finding.ingest@1.0.0" {
			foundAlias = true
		}
	}
	if !foundAlias {
		t.Fatal("legacy RGO finding alias was not registered")
	}
	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	metadata := verifiedAuthorityMetadata(t, "N07", "N07", "rgo.finding.ingest", "rgo-alias-correlation")
	metadata["rgo_envelope_json"] = string(raw)
	result, err := e.Execute(context.Background(), "rgo.finding.ingest", []float64{0}, metadata)
	if err != nil {
		t.Fatal(err)
	}
	if result.Status != "ok" || !sink.called {
		t.Fatalf("legacy RGO finding alias did not reach SARA sink: %#v", result)
	}
}

func TestRegisterOperationRejectsUnverifiedAuthority(t *testing.T) {
	e := newTestEngine(t)
	if err := RegisterOperation(e, &fakeSink{}); err != nil {
		t.Fatal(err)
	}
	env := validEnvelope()
	raw, err := json.Marshal(env)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.Execute(context.Background(), "rgo.ingest@1.0.0", []float64{0}, map[string]string{
		"rgo_envelope_json": string(raw),
	})
	if err == nil || err.Error() != "RGO_PEER_AUTHORITY_NOT_VERIFIED" {
		t.Fatalf("expected authority boundary rejection, got %v", err)
	}
}

func TestRegisterOperationRejectsMissingEnvelope(t *testing.T) {
	n, err := neural.New(2, 0.05)
	if err != nil {
		t.Fatal(err)
	}
	c, err := prefrontal.New(0.1, 4)
	if err != nil {
		t.Fatal(err)
	}
	g := supergpu.New(nil)
	e, err := orchestrator.New(n, c, g)
	if err != nil {
		t.Fatal(err)
	}
	if err := RegisterOperation(e, &fakeSink{}); err != nil {
		t.Fatal(err)
	}

	message := protocol.NewMessage("N02", "N07", "command", "rgo.ingest@1.0.0", []float64{0})
	message.CorrelationID = "rgo-missing-envelope-correlation"
	message.Metadata = verifiedAuthorityMetadata(t, "N02", "N07", "rgo.ingest@1.0.0", message.CorrelationID)
	_, err = e.Submit(context.Background(), message)
	if err == nil || err.Error() != "metadata.rgo_envelope_json is required" {
		t.Fatalf("expected missing envelope error, got %v", err)
	}
}
