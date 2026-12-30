package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSwarmReadinessNative(t *testing.T) {
	root, _ := filepath.Abs("..")
	source := filepath.Join(root, "integrations/external/swarmclaw")
	if _, err := os.Stat(filepath.Join(source, "src/lib/server/protocols/dag-scheduler.ts")); err != nil {
		t.Skip("exact native source unavailable")
	}
	node := os.Getenv("N07_SWARM_TEST_NODE")
	if node == "" {
		t.Skip("node runtime not configured")
	}
	a := NewSwarmReadiness(node, filepath.Join(root, "integrations/swarmclaw-readiness/audit.mjs"), source)
	raw := json.RawMessage(`{"steps":[{"id":"root","dependsOnStepIds":[]},{"id":"a","dependsOnStepIds":["root"]},{"id":"b","dependsOnStepIds":["root"]},{"id":"c","dependsOnStepIds":["b"]}],"entryStepId":"root","stepState":{"root":"completed","b":"failed"}}`)
	r, e := a.Audit(context.Background(), raw)
	if e != nil || !r.DagMode || r.ExecutionAuthorized || len(r.Ready) != 1 || r.Ready[0] != "a" || r.StepState["c"] != "failed" {
		t.Fatal(r, e)
	}
	for _, x := range []string{`{"steps":[{"id":"a","dependsOnStepIds":["b"]},{"id":"b","dependsOnStepIds":["a"]}],"entryStepId":"a","stepState":{}}`, `{"steps":[{"id":"a","dependsOnStepIds":[]},{"id":"b","dependsOnStepIds":["a"]}],"entryStepId":"b","stepState":{}}`, `{"steps":[{"id":"a","dependsOnStepIds":[]},{"id":"b","dependsOnStepIds":["a"]}],"entryStepId":"a","stepState":{"b":"ready"}}`, `{"steps":[{"id":"a","dependsOnStepIds":[]}],"entryStepId":"a","stepState":{},"executionAuthorized":true}`} {
		if _, e = a.Audit(context.Background(), json.RawMessage(x)); e == nil {
			t.Fatal("invalid input accepted")
		}
	}
}
