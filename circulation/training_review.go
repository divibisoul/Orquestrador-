package circulation

import (
	"context"
	"encoding/base64"
	"errors"
	"github.com/divibisoul/Orquestrador-/orchestrator"
)

// Existing owner-authenticated V3 route, no evaluator inside transport.
func NewTrainingReviewer(call OwnerMeshCall, key string) orchestrator.TrainingReview {
	return func(ctx context.Context, a orchestrator.TrainingAction) (map[string]any, error) {
		if call == nil || len(key) < 32 {
			return nil, errors.New("TRAINING_REVIEW_ROUTE_UNCONFIGURED")
		}
		event, err := newSourceID()
		if err != nil {
			return nil, err
		}
		corr, err := newSourceID()
		if err != nil {
			return nil, err
		}
		body := map[string]any{"origin": "N07", "target": "CCRO", "eventId": event, "correlationId": corr, "type": "soul.observation", "data": map[string]any{"kind": "ccro.training.permit.request@1.0.0", "action": a}}
		packet, err := SignOrigin("N07", "CCRO", Event, corr, body, key)
		if err != nil {
			return nil, err
		}
		reply, err := call(ctx, "N01", "sara.origin.circulation@1.0.0", map[string]any{"capability": Event, "packet": packet}, corr)
		if err != nil {
			return nil, err
		}
		outer, ok := reply["payload"].(map[string]any)
		if !ok {
			return nil, errors.New("TRAINING_REVIEW_PAYLOAD_INVALID")
		}
		rec, err := VerifyOwnerReceipt("N07", "CCRO", Event, corr, outer, key)
		if err != nil {
			return nil, err
		}
		b64, _ := packet["body_b64"].(string)
		raw, err := base64.StdEncoding.Strict().DecodeString(b64)
		if err != nil || rec["bodySha256"] != localHash(raw) || rec["eventId"] != event || rec["state"] != "CONSUMED" || rec["ccro_validation"] != true {
			return nil, errors.New("TRAINING_REVIEW_IDENTITY")
		}
		r, ok := rec["training_permit"].(map[string]any)
		if !ok {
			return nil, errors.New("TRAINING_REVIEW_MISSING")
		}
		return r, nil
	}
}
