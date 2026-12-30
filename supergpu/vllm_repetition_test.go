package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestVLLMRepetitionNative(t *testing.T) {
	root, _ := filepath.Abs("..")
	source := filepath.Join(root, "integrations/external/vllm")
	if _, err := os.Stat(filepath.Join(source, "vllm/v1/core/sched/utils.py")); err != nil {
		t.Skip("native pinned source not materialized")
	}
	a := NewVLLMRepetition("/usr/bin/python3", filepath.Join(root, "integrations/vllm-repetition/audit.py"), source)
	for _, tc := range []struct {
		raw  string
		want bool
	}{{`{"token_ids":[9,7,8,7,8,7,8],"min_pattern_size":2,"max_pattern_size":3,"min_count":3}`, true}, {`{"token_ids":[9,7,8,7,8,7,9],"min_pattern_size":2,"max_pattern_size":3,"min_count":3}`, false}, {`{"token_ids":[4,4],"min_pattern_size":1,"max_pattern_size":1,"min_count":3}`, false}} {
		r, e := a.Audit(context.Background(), json.RawMessage(tc.raw))
		if e != nil || r.Detected != tc.want || r.InferenceExecuted || r.GenerationStopped {
			t.Fatal(r, e)
		}
	}
	for _, x := range []string{`{"token_ids":[1,1],"min_pattern_size":0,"max_pattern_size":2,"min_count":2}`, `{"token_ids":[1,1],"min_pattern_size":1,"max_pattern_size":2,"min_count":1}`, `{"token_ids":[1,1],"min_pattern_size":1,"max_pattern_size":2,"min_count":2,"stop_generation":true}`} {
		if _, e := a.Audit(context.Background(), json.RawMessage(x)); e == nil {
			t.Fatal("invalid accepted")
		}
	}
}
