package orchestrator

import (
	"context"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"os"
	"path/filepath"
	"testing"
)

func TestSGLangPrefixRejectsUnsupportedCacheClaims(t *testing.T) {
	e := newMeshGPUHarness(t)
	defer e.Shutdown(context.Background())
	root, _ := filepath.Abs("..")
	if _, err := os.Stat(filepath.Join(root, "integrations/external/sglang/python/sglang/srt/mem_cache/radix_cache.py")); err != nil {
		t.Skip("pinned SGLang source not materialized")
	}
	a := supergpu.NewSGLangPrefix("/usr/bin/python3", filepath.Join(root, "integrations/sglang-prefix/audit.py"), filepath.Join(root, "integrations/external/sglang"))
	if err := RegisterSGLangPrefix(e, a); err != nil {
		t.Fatal(err)
	}
	valid := `{"left":{"tokens":[1,2,3],"namespace":"s","tokenizer":"t","cache_salt":"a"},"right":{"tokens":[1,2,4],"namespace":"s","tokenizer":"t","cache_salt":"a"},"page_size":2,"bigram":false}`
	call := func(raw string) (protocol.Result, error) {
		m := protocol.NewMessage(protocol.N06, protocol.N07, "request", SGLangPrefixOperation, nil)
		m.Metadata["sglang_prefix_json"] = raw
		return e.Submit(context.Background(), m)
	}
	if _, err := call(valid[:len(valid)-1] + `,"cache_hit":true}`); err == nil {
		t.Fatal("caller cache assertion accepted")
	}
	r, err := call(valid)
	if err != nil || r.Metadata["sglang_prefix_json"] == "" {
		t.Fatal(r, err)
	}
}
