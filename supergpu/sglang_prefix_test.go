package supergpu

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestSGLangNativePrefixAndIdentityIsolation(t *testing.T) {
	root, _ := filepath.Abs("..")
	if _, err := os.Stat(filepath.Join(root, "integrations/external/sglang/python/sglang/srt/mem_cache/radix_cache.py")); err != nil {
		t.Skip("pinned SGLang source not materialized")
	}
	adapter := NewSGLangPrefix("/usr/bin/python3", filepath.Join(root, "integrations/sglang-prefix/audit.py"), filepath.Join(root, "integrations/external/sglang"))
	a := SGLangKey{Tokens: []int64{1, 2, 3, 4, 5, 6}, Namespace: "scope", Tokenizer: "fixture", CacheSalt: "salt"}
	b := SGLangKey{Tokens: []int64{1, 2, 3, 4, 5, 9}, Namespace: "scope", Tokenizer: "fixture", CacheSalt: "salt"}
	p, err := adapter.Audit(context.Background(), SGLangPrefixRequest{Left: a, Right: b, PageSize: 2})
	if err != nil {
		t.Fatal(err)
	}
	if p.Common != 5 || p.Aligned != 4 || p.KVAccessed || p.RoutingChanged || p.TokensReturned {
		t.Fatalf("invalid receipt: %+v", p)
	}
	b.Namespace = "other"
	if _, err := adapter.Audit(context.Background(), SGLangPrefixRequest{Left: a, Right: b, PageSize: 2}); err == nil {
		t.Fatal("cross namespace comparison accepted")
	}
	if NewSGLangPrefix("/usr/bin/python3", filepath.Join(root, "integrations/sglang-prefix/audit.py"), t.TempDir()).Configured() {
		t.Fatal("missing source advertised")
	}
}
