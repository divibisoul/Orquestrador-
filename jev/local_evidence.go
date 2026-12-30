// Local structural JEV evidence through its owner source. No provider inference.
package jev

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const JEVTypedPin = "6bc07cf18b0641ea92343d8c589cfb922108b802"
const maxJEVInput = 256 * 1024

type LocalEvidence struct {
	python, script, digest, node, root string
	catalogDigests                     map[string]string
	slots                              chan struct{}
}

func NewLocalEvidenceFromEnv() *LocalEvidence {
	c := &LocalEvidence{python: os.Getenv("N07_JEV_GUARDRAIL_PYTHON"), script: os.Getenv("N07_JEV_GUARDRAIL_SCRIPT"), digest: os.Getenv("N07_JEV_GUARDRAIL_SHA256"), node: os.Getenv("N07_JEV_CATALOG_NODE"), root: os.Getenv("N07_JEV_CATALOG_ROOT"), catalogDigests: map[string]string{
		"jev-resident-runtime.mjs": os.Getenv("N07_JEV_CATALOG_RUNTIME_SHA256"), "jev-resident-agent.mjs": os.Getenv("N07_JEV_CATALOG_AGENT_SHA256"), "jev-capability-fabric.mjs": os.Getenv("N07_JEV_CATALOG_FABRIC_SHA256")}, slots: make(chan struct{}, 2)}
	return c
}
func verifiedBytes(path, digest string, max int64) ([]byte, bool) {
	if !filepath.IsAbs(path) || len(digest) != 64 {
		return nil, false
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > max {
		return nil, false
	}
	raw, err := io.ReadAll(io.LimitReader(f, max+1))
	if err != nil || int64(len(raw)) > max {
		return nil, false
	}
	h := sha256.Sum256(raw)
	return raw, hex.EncodeToString(h[:]) == strings.ToLower(digest)
}
func (c *LocalEvidence) GuardrailConfigured() bool {
	if c == nil || !filepath.IsAbs(c.python) {
		return false
	}
	_, ok := verifiedBytes(c.script, c.digest, 64*1024)
	return ok
}
func (c *LocalEvidence) CatalogConfigured() bool {
	if c == nil || !filepath.IsAbs(c.node) || !filepath.IsAbs(c.root) {
		return false
	}
	for file, digest := range c.catalogDigests {
		if _, ok := verifiedBytes(filepath.Join(c.root, "scripts", file), digest, 128*1024); !ok {
			return false
		}
	}
	return true
}
func (c *LocalEvidence) Status() map[string]any {
	return map[string]any{"owner": "JEV", "gateway": "N07", "typed_guardrail_configured": c.GuardrailConfigured(), "catalog_configured": c.CatalogConfigured(), "external_jev_model_configured": strings.TrimSpace(os.Getenv("JEV_API_KEY")) != "", "external_jev_provider_execution": "NOT_VERIFIED_BY_LOCAL_GUARDRAIL", "typed_source_pin": JEVTypedPin}
}

type boundedOutput struct {
	b     bytes.Buffer
	limit int
}

func (o *boundedOutput) Write(p []byte) (int, error) {
	if len(p) > o.limit-o.b.Len() {
		return 0, errors.New("output limit")
	}
	return o.b.Write(p)
}
func (c *LocalEvidence) exec(ctx context.Context, binary string, args []string, input []byte, limit int) (map[string]any, error) {
	if ctx == nil {
		return nil, errors.New("JEV_CONTEXT_REQUIRED")
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return nil, errors.New("JEV_LOCAL_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	// No provider credentials, shell, external network request or remote model command.
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(input)
	out := &boundedOutput{limit: limit}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, errors.New("JEV_LOCAL_SOURCE_EXECUTION_UNCONFIRMED")
	}
	var v map[string]any
	if err := json.Unmarshal(out.b.Bytes(), &v); err != nil || v == nil {
		return nil, errors.New("JEV_LOCAL_RECEIPT_INVALID")
	}
	return v, nil
}
func (c *LocalEvidence) Validate(ctx context.Context, input []byte) (map[string]any, error) {
	if c == nil || !filepath.IsAbs(c.python) {
		return nil, errors.New("JEV_GUARDRAIL_NOT_CONFIGURED")
	}
	if len(input) == 0 || len(input) > maxJEVInput {
		return nil, errors.New("JEV_GUARDRAIL_INPUT_BOUND")
	}
	raw, ok := verifiedBytes(c.script, c.digest, 64*1024)
	if !ok {
		return nil, errors.New("JEV_GUARDRAIL_SOURCE_UNVERIFIED")
	}
	result, err := c.exec(ctx, c.python, []string{"-I", "-B", "-c", string(raw)}, input, 8192)
	if err != nil {
		return nil, err
	}
	if result["source_pin"] != JEVTypedPin || result["native_engine"] != "pydantic_ai.Tool.function_schema.validator" || result["provider_executed"] != false || result["policy_state"] != "STRUCTURAL_ONLY_NO_ACTION_AUTHORIZED" {
		return nil, errors.New("JEV_GUARDRAIL_RECEIPT_INVALID")
	}
	hashes, ok := result["native_source_hashes"].(map[string]any)
	if !ok || hashes["_function_schema.py"] != "15b52bb06f88edd6fa12ed5f45b6edb0733140e480c15f1c10034016f3dca031" || hashes["tools.py"] != "9fefaecdeeffc283f1937bf682a602562b2af98fedf713bb12f7e256e33dd39b" {
		return nil, errors.New("JEV_GUARDRAIL_NATIVE_SOURCE_MISMATCH")
	}
	if result["valid"] != true {
		return result, errors.New("JEV_TYPED_CONTRACT_REJECTED")
	}
	if result["code"] != "JEV_TYPED_CONTRACT_VERIFIED" {
		return nil, errors.New("JEV_GUARDRAIL_RECEIPT_INVALID")
	}
	return result, nil
}
func (c *LocalEvidence) Catalog(ctx context.Context) (map[string]any, error) {
	if !c.CatalogConfigured() {
		return nil, errors.New("JEV_CATALOG_SOURCE_UNVERIFIED")
	}
	result, err := c.exec(ctx, c.node, []string{filepath.Join(c.root, "scripts", "jev-resident-runtime.mjs")}, nil, 128*1024)
	if err != nil {
		return nil, err
	}
	fabric, ok := result["fabric"].(map[string]any)
	if !ok || fabric["providerCount"] != float64(25) || result["executionBoundary"] != "N07:jev.systemone@1.0.0" || result["runtimeState"] != "CATALOG_ONLY_PROVIDER_RUNTIME_NOT_EXECUTED" {
		return nil, errors.New("JEV_CATALOG_RECEIPT_INVALID")
	}
	executable, ok := result["executableCapabilities"].([]any)
	if !ok || len(executable) != 0 {
		return nil, errors.New("JEV_CATALOG_EXECUTION_INVENTED")
	}
	providers, ok := fabric["providers"].([]any)
	if !ok || len(providers) != 25 {
		return nil, errors.New("JEV_CATALOG_RECEIPT_INVALID")
	}
	return result, nil
}
