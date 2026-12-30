package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestSmolAgentsNativeMetrics(t *testing.T) {
	root, _ := filepath.Abs("..")
	source := filepath.Join(root, "integrations/external/smolagents")
	if _, e := os.Stat(filepath.Join(source, "src/smolagents/monitoring.py")); e != nil {
		t.Skip("pinned source unavailable")
	}
	a := NewSmolMetrics("/usr/bin/python3", filepath.Join(root, "integrations/smolagents-metrics-audit/audit.py"), source)
	raw := json.RawMessage(`{"steps":[{"duration_ms":125,"token_usage":{"input_tokens":3,"output_tokens":4}},{"duration_ms":17,"token_usage":null},{"duration_ms":2,"token_usage":{"input_tokens":8,"output_tokens":9}}]}`)
	got, e := a.Audit(context.Background(), raw)
	if e != nil || got.InputTokens != 11 || got.OutputTokens != 13 || got.TotalTokens != 24 || got.UnreportedSteps != 1 || got.TotalDurationMS != 144 || !got.ResetVerified || got.ProviderCalled {
		t.Fatal(got, e)
	}
	for _, v := range []string{`{"steps":[{"duration_ms":-1,"token_usage":null}]}`, `{"steps":[{"duration_ms":1,"token_usage":{"input_tokens":-1,"output_tokens":0}}]}`, `{"steps":[{"duration_ms":1,"token_usage":null}],"billed":true}`} {
		if _, e = a.Audit(context.Background(), json.RawMessage(v)); e == nil {
			t.Fatal("invalid accepted")
		}
	}
}
