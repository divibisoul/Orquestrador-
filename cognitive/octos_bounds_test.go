package cognitive

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestOctosRejectsUnreviewedBinaryAndBoundsOutput(t *testing.T) {
	// This file is deliberately never executable as a trusted artifact.
	file := filepath.Join(t.TempDir(), "unreviewed")
	data := []byte("not the pinned native binary")
	if err := os.WriteFile(file, data, 0600); err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(data)
	a := &octosAudit{file, hex.EncodeToString(digest[:]), make(chan struct{}, 2)}
	if f := a.verifiedBinary(); f != nil {
		f.Close()
		t.Fatal("self-asserted digest authorized executable")
	}
	a.digest = octosBinarySHA
	if f := a.verifiedBinary(); f != nil {
		f.Close()
		t.Fatal("incorrect bytes accepted")
	}
	var out octosLimitedOutput
	if n, err := out.Write(bytes.Repeat([]byte{'x'}, 8192)); n != 8192 || err != nil {
		t.Fatal(n, err)
	}
	if _, err := out.Write([]byte{'x'}); err == nil {
		t.Fatal("unbounded output")
	}
}
func TestOctosRepeatedResponseDoesNotCountAndUnknownBreaksSequence(t *testing.T) {
	a := octosFromEnv()
	if a == nil {
		t.Skip("native fixture required")
	}
	tr := a.newTracker()
	ctx := context.Background()
	step := Step{Capability: "support.context.rank@1.0.0", CorrelationID: "scope", Payload: map[string]any{"query": "q"}}
	obs := Observation{OK: true, Peer: "N06"}
	response := func(id string) map[string]any {
		return map[string]any{"id": id, "kind": "response", "source": "N06", "target": "N07", "correlationId": "scope", "capability": step.Capability, "payload": map[string]any{"status": "VERIFIED", "readOnly": true, "result": "same"}}
	}
	for i := 0; i < 2; i++ {
		p := tr.observe(ctx, step, obs, response(fmt.Sprint(i)))
		if p.Status != "NO_REPETITION_SIGNAL" || p.NativeBinarySHA256 != octosBinarySHA {
			t.Fatalf("initial %v", p)
		}
	}
	p := tr.observe(ctx, step, obs, response("1"))
	if p.Status != "NOT_OBSERVABLE" || p.Observations != 2 || p.NativeBinarySHA256 != "" {
		t.Fatalf("duplicate %v", p)
	}
	p = tr.observe(ctx, step, obs, response("fresh"))
	if p.Status != "NO_REPETITION_SIGNAL" {
		t.Fatalf("duplicate did not reset %v", p)
	}
	bad := response("bad")
	bad["payload"].(map[string]any)["readOnly"] = false
	p = tr.observe(ctx, step, obs, bad)
	if p.Status != "NOT_OBSERVABLE" || p.Observations != 3 {
		t.Fatalf("unverified %v", p)
	}
}
