package circulation

import (
	"context"
	"encoding/json"
	"github.com/divibisoul/Orquestrador-/learning"
	"log"
	"time"
)

// ObserveCase sends a separate authenticated measurement only after the
// existing fruit receipt is confirmed. It never repeats training or fruit publication.
func (p *LearningSandhiPublisher) ObserveCase(c learning.LearningCaseObservation) {
	if !learningHex.MatchString(c.CycleID) || !learningRef.MatchString(c.CorrelationID) || !learningHex.MatchString(c.EffectHash) {
		return
	}
	p.mu.Lock()
	if p.closed || p.active >= 4 {
		p.mu.Unlock()
		return
	}
	p.active++
	p.wg.Add(1)
	p.mu.Unlock()
	go func() {
		defer p.wg.Done()
		defer func() { p.mu.Lock(); p.active--; p.mu.Unlock() }()
		ctx, cancel := context.WithTimeout(p.ctx, 8*time.Second)
		defer cancel()
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var fruit map[string]any
		for {
			p.mu.Lock()
			status, ok := p.statuses[c.CycleID]
			p.mu.Unlock()
			if ok && status.State == "SANDHI_RESULT_RECEIVED" && status.ReceiptAuth != nil && status.ReceiptAuth.SourceVerified && status.Sandhi["status"] == "SANDHI_COMMIT" {
				fruit = status.Sandhi
				break
			}
			if ok && status.State != "PENDING" {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-tick.C:
			}
		}
		data := map[string]any{"kind": "ccro.sandhi.learning-case@1.0.0", "fruit_id": fruit["fruit_id"], "record_sha256": fruit["record_sha256"], "measurement": c}
		r, e := p.source.Publish(ctx, "CCRO", data)
		if e != nil {
			log.Print("N07_SANDHI_CASE_UNCONFIRMED")
			return
		}
		proof, ok := r["learning_case"].(map[string]any)
		auth, aok := r["_n07_local_receipt_authentication"].(*LearningReceiptAuthentication)
		if !ok || !aok || !auth.SourceVerified {
			log.Print("N07_SANDHI_CASE_UNCONFIRMED")
			return
		}
		summary := map[string]any{"cycle_id": c.CycleID, "fruit_id": fruit["fruit_id"], "case": proof, "receipt_authentication": auth}
		if b, e := json.Marshal(summary); e == nil {
			log.Printf("N07_SANDHI_CASE_STATUS %s", b)
		}
	}()
}
