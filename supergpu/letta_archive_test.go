package supergpu

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestLettaArchiveNativeMemoryProjection(t *testing.T) {
	root, _ := filepath.Abs("..")
	source := filepath.Join(root, "integrations/external/letta-v1-archive")
	if _, e := os.Stat(filepath.Join(source, "letta/services/memory_repo/path_mapping.py")); e != nil {
		t.Skip("archive source not materialized")
	}
	a := NewLettaArchive("/usr/bin/python3", filepath.Join(root, "integrations/letta-archive-memory-audit/audit.py"), source)
	raw := json.RawMessage(`{"path":"skills/recovery/SKILL.md","content":"---\ndescription: Recovery\nread_only: true\nmetadata: {origin: fixture}\n---\nfruit"}`)
	got, e := a.Audit(context.Background(), raw)
	if e != nil || got.Label != "skills/recovery" || got.BodyBytes != 5 || !got.ReadOnly || got.Persisted || got.AuthorityTransferred || len(got.Fields) != 3 {
		t.Fatal(got, e)
	}
	ignored, e := a.Audit(context.Background(), json.RawMessage(`{"path":"skills/recovery/notes.md","content":"fixture"}`))
	if e != nil || ignored.State != "IGNORED_BY_NATIVE_MAPPING" || ignored.Label != "" {
		t.Fatal(ignored, e)
	}
	for _, raw := range []string{`{"path":"../secret.md","content":"x"}`, `{"path":"x.md","content":"---\nmetadata: &x {origin: fixture}\n---\nfruit"}`, `{"path":"x.md","content":"---\nread_only: true\nread_only: false\n---\nx"}`, `{"path":"x.md","content":"x","persist":true}`} {
		if _, e = a.Audit(context.Background(), json.RawMessage(raw)); e == nil {
			t.Fatal("invalid input accepted")
		}
	}
}
