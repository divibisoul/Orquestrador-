package agentarsenal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func eccFixture(t *testing.T) *ECCLineage {
	t.Helper()
	for env, out := range map[string]string{"SOUL_ECC_TEST_NODE": "N07_ECC_LINEAGE_NODE", "SOUL_ECC_TEST_BRIDGE": "N07_ECC_LINEAGE_BRIDGE", "SOUL_ECC_TEST_SOURCE": "N07_ECC_LINEAGE_SOURCE"} {
		value := os.Getenv(env)
		if value == "" {
			t.Skip("exact native ECC fixture required")
		}
		t.Setenv(out, value)
	}
	t.Setenv("N07_ECC_LINEAGE_BRIDGE_SHA256", ECCLineageBridgeSHA)
	return NewECCLineageFromEnv()
}
func TestECCLineageNativeBaselineDriftAndBounds(t *testing.T) {
	c := eccFixture(t)
	if !c.Configured() {
		t.Fatal("pinned configuration not recognized")
	}
	ctx := context.Background()
	baseline, err := c.Verify(ctx, []byte(`{"mode":"baseline"}`))
	if err != nil || baseline["status"] != "SOURCE_PIN_BASELINE_ALIGNED" || baseline["entry_count"] != float64(24) || baseline["lineage_valid"] != true {
		t.Fatalf("baseline: %+v %v", baseline, err)
	}
	var h, m map[string]any
	for file, out := range map[string]*map[string]any{"hooks/hooks.json": &h, "hooks/hooks.metadata.json": &m} {
		b, err := os.ReadFile(filepath.Join(c.source, file))
		if err != nil || json.Unmarshal(b, out) != nil {
			t.Fatal("fixture unavailable")
		}
	}
	// Change a data string, never execute it; raw strings must not leak.
	entries := h["hooks"].(map[string]any)["PreToolUse"].([]any)
	hooks := entries[0].(map[string]any)["hooks"].([]any)
	hooks[0].(map[string]any)["command"] = "PRIVATE_MARKER_NEVER_EXECUTE"
	pair, _ := json.Marshal(map[string]any{"mode": "verify", "hooks_config": h, "metadata": m})
	r, err := c.Verify(ctx, pair)
	raw, _ := json.Marshal(r)
	if err != nil || r["status"] != "DRIFT_DETECTED" || r["lineage_valid"] != false || r["native_comparison_executed"] != true || strings.Contains(string(raw), "PRIVATE_MARKER") {
		t.Fatalf("bad drift receipt: %+v %v", r, err)
	}
	if _, err := c.Verify(ctx, make([]byte, 256*1024+1)); err == nil || err.Error() != "ECC_LINEAGE_INPUT_BOUND" {
		t.Fatal("oversize input accepted")
	}
	bad := &ECCLineage{node: c.node, bridge: c.bridge, digest: c.digest, source: t.TempDir(), slots: make(chan struct{}, 2)}
	if r, err := bad.Verify(ctx, []byte(`{"mode":"baseline"}`)); err == nil || r["status"] != "SOURCE_UNVERIFIED" {
		t.Fatalf("wrong source certified: %+v %v", r, err)
	}
	var bounded eccBoundedOutput
	if _, err := io.Copy(&bounded, strings.NewReader(strings.Repeat("x", 8193))); err == nil || bounded.b.Len() > 8192 {
		t.Fatal("output cap bypass")
	}
}
func TestECCLineageRejectsSelfHashedUnknownBridge(t *testing.T) {
	path := filepath.Join(t.TempDir(), "verify.cjs")
	raw := []byte("throw new Error('do not run')")
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	hash := sha256.Sum256(raw)
	c := &ECCLineage{node: "/nonexistent", bridge: path, digest: hex.EncodeToString(hash[:]), source: t.TempDir()}
	if c.Configured() {
		t.Fatal("arbitrary self-hashed bridge accepted")
	}
	if _, err := c.Verify(context.Background(), []byte(`{"mode":"baseline"}`)); err == nil || err.Error() != "ECC_LINEAGE_SOURCE_UNVERIFIED" {
		t.Fatal(err)
	}
}
