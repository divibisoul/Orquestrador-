package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestAgentScopeChunkNative(t *testing.T) {
	root, _ := filepath.Abs("..")
	source := filepath.Join(root, "integrations/external/agentscope")
	if _, e := os.Stat(filepath.Join(source, "src/agentscope/rag/_chunker/_approx_token_chunker.py")); e != nil {
		t.Skip("pinned native source unavailable")
	}
	a := NewAgentScopeChunk("/usr/bin/python3", filepath.Join(root, "integrations/agentscope-chunk-audit/audit.py"), source)
	raw := json.RawMessage(`{"sections":[{"id":"first","text":"abcdefghijklmnopqrstu"},{"id":"second","text":"é😀abcê😀xyz"}],"chunk_size":2,"overlap":1}`)
	got, e := a.Audit(context.Background(), raw)
	if e != nil || !got.CoverageVerified || got.Persisted || got.EmbeddingExecuted || len(got.Chunks) < 3 {
		t.Fatal(got, e)
	}
	if got.Chunks[0].SectionID != "first" || got.Chunks[0].Start != 0 || got.Chunks[0].End != 8 || got.Chunks[1].Start != 4 {
		t.Fatal(got)
	}
	for _, v := range []string{`{"sections":[{"id":"x","text":"abc"}],"chunk_size":1,"overlap":1}`, `{"sections":[{"id":"x","text":"abc"},{"id":"x","text":"def"}],"chunk_size":2,"overlap":1}`, `{"sections":[{"id":"x","text":"abc"}],"chunk_size":2,"overlap":1,"persist":true}`} {
		if _, e = a.Audit(context.Background(), json.RawMessage(v)); e == nil {
			t.Fatal("invalid input accepted")
		}
	}
}
