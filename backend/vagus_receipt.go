package backend

import (
	"context"
	"log"
	"strings"
	"time"
)

// VagusReceipt is a metadata-only observation of SARA's canonical HTTP outcome.
// F-VAGUS-NATS-01: SARA remains the one owner of Vagus effects; NATS is transport.
// P: reciprocal observation separates original effect and receipt.
// L: request and response identities must match; no payload is exported.
// R: only confirmed correlation is fed back to the optional receipt publisher.
type VagusReceipt struct {
	MessageID     string `json:"message_id"`
	CorrelationID string `json:"correlation_id"`
	Source        string `json:"source"`
	Target        string `json:"target"`
	Type          string `json:"type"`
	SourceCommit  string `json:"transport_source_commit"`
	Scope         string `json:"scope"`
}

const NATSRecoveredCommit = "f90b0a9f9df8f42a634a4f5351df1594dada4184"

func (p *SARAProxy) observeVagusReceipt(ctx context.Context, input, output map[string]any, correlation string) string {
	value, _ := output["event"].(map[string]any)
	str := func(m map[string]any, key string) string { v, _ := m[key].(string); return v }
	r := VagusReceipt{MessageID: str(input, "message_id"), CorrelationID: str(input, "correlation_id"), Source: str(input, "source"), Target: str(input, "target"), Type: str(input, "type"), SourceCommit: NATSRecoveredCommit, Scope: "SARA_HTTP_ACCEPTED_NOT_EFFECT_OR_CONSUMER_ACK"}
	if output["operation"] != "vagus" || strings.TrimSpace(r.MessageID) == "" || strings.TrimSpace(r.CorrelationID) == "" || strings.TrimSpace(r.Source) == "" || strings.TrimSpace(r.Target) == "" || strings.TrimSpace(r.Type) == "" || r.CorrelationID != correlation || str(value, "id") != r.MessageID || str(value, "event_id") != r.MessageID || str(value, "correlation_id") != r.CorrelationID || str(value, "source_module") != r.Source || str(value, "target_module") != r.Target || str(value, "event_type") != r.Type {
		log.Print("Vagus receipt transport: IDENTITY_UNVERIFIED")
		return "IDENTITY_UNVERIFIED"
	}
	bounded, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := p.VagusReceiptObserver(bounded, r); err != nil {
		// Do not retry SARA on receipt failure or claim the original effect failed.
		log.Print("Vagus receipt transport: UNCONFIRMED")
		return "UNCONFIRMED"
	}
	return "BROKER_ACKNOWLEDGED"
}
