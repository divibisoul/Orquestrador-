package jev

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalEvidenceDoesNotExecuteUnverifiedSource(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "guard.py")
	raw := []byte("original")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("N07_JEV_GUARDRAIL_PYTHON", "/nonexistent")
	t.Setenv("N07_JEV_GUARDRAIL_SCRIPT", path)
	t.Setenv("N07_JEV_GUARDRAIL_SHA256", fmt.Sprintf("%x", sha256.Sum256(raw)))
	e := NewLocalEvidenceFromEnv()
	if !e.GuardrailConfigured() {
		t.Fatal("source bytes not recognized")
	}
	if err := os.WriteFile(path, []byte("changed"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := e.Validate(context.Background(), []byte("{}")); err == nil || err.Error() != "JEV_GUARDRAIL_SOURCE_UNVERIFIED" {
		t.Fatal(err)
	}
}
