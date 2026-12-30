package agentarsenal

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

const ECCLineagePin = "ef648e01899ba3e8dc6371642deaaf64b4477775"
const ECCLineageBridgeSHA = "7170d3c99cfdeb0cae558e5ba119e02f19e928ff96baf35cbd19c288e313e24e"
const eccNativeSHA = "1f956ee3f98c43213b247d347389fb202c40bbab9e908a3fdc78b760f2891808"

type ECCLineage struct {
	node, bridge, digest, source string
	slots                        chan struct{}
}

func NewECCLineageFromEnv() *ECCLineage {
	return &ECCLineage{node: os.Getenv("N07_ECC_LINEAGE_NODE"), bridge: os.Getenv("N07_ECC_LINEAGE_BRIDGE"), digest: os.Getenv("N07_ECC_LINEAGE_BRIDGE_SHA256"), source: os.Getenv("N07_ECC_LINEAGE_SOURCE"), slots: make(chan struct{}, 2)}
}
func (c *ECCLineage) verifiedBridge() ([]byte, bool) {
	if c == nil || !filepath.IsAbs(c.node) || !filepath.IsAbs(c.bridge) || !filepath.IsAbs(c.source) || strings.ToLower(c.digest) != ECCLineageBridgeSHA {
		return nil, false
	}
	nodeInfo, err := os.Stat(c.node)
	if err != nil || !nodeInfo.Mode().IsRegular() || nodeInfo.Mode().Perm()&0111 == 0 {
		return nil, false
	}
	sourceInfo, err := os.Stat(c.source)
	if err != nil || !sourceInfo.IsDir() {
		return nil, false
	}
	f, err := os.Open(c.bridge)
	if err != nil {
		return nil, false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 64*1024 {
		return nil, false
	}
	b, err := io.ReadAll(io.LimitReader(f, 64*1024+1))
	if err != nil || len(b) > 64*1024 {
		return nil, false
	}
	h := sha256.Sum256(b)
	return b, hex.EncodeToString(h[:]) == strings.ToLower(c.digest)
}
func (c *ECCLineage) Configured() bool { _, ok := c.verifiedBridge(); return ok }
func (c *ECCLineage) Status() map[string]any {
	return map[string]any{"configured": c.Configured(), "native_owner": "N07", "source_pin": ECCLineagePin, "scope": "LOCAL_ECC_METADATA_ALIGNMENT_NOT_HOOK_EXECUTION", "runtime_proof": "CONFIGURATION_IS_NOT_EXECUTION"}
}

type eccBoundedOutput struct{ b bytes.Buffer }

func (o *eccBoundedOutput) Write(p []byte) (int, error) {
	if len(p) > 8192-o.b.Len() {
		return 0, errors.New("ECC_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
func (c *ECCLineage) Verify(ctx context.Context, payload []byte) (map[string]any, error) {
	raw, ok := c.verifiedBridge()
	if !ok {
		return nil, errors.New("ECC_LINEAGE_SOURCE_UNVERIFIED")
	}
	if ctx == nil || len(payload) == 0 || len(payload) > 256*1024 {
		return nil, errors.New("ECC_LINEAGE_INPUT_BOUND")
	}
	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	default:
		return nil, errors.New("ECC_LINEAGE_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	// Execute precisely the checked bridge bytes, fixed source root, no shell/credentials.
	cmd := exec.CommandContext(ctx, c.node, "-e", string(raw)+"\nmodule.exports.main(process.argv[1]);", c.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(payload)
	out := &eccBoundedOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if err := cmd.Run(); err != nil {
		return nil, errors.New("ECC_LINEAGE_EXECUTION_UNCONFIRMED")
	}
	var receipt map[string]any
	if json.Unmarshal(out.b.Bytes(), &receipt) != nil || !validECCReceipt(receipt) {
		return nil, errors.New("ECC_LINEAGE_RECEIPT_INVALID")
	}
	switch receipt["status"] {
	case "SOURCE_PIN_BASELINE_ALIGNED", "ALIGNED_UNATTESTED_PAIR", "DRIFT_DETECTED", "INVALID_STRUCTURE", "INPUT_BOUND":
		// A verified domain refusal is a completed diagnostic, not a failure
		// of the native N07 engine. It never grants hook execution authority.
		return receipt, nil
	case "SOURCE_UNVERIFIED", "UNCONFIRMED_METADATA_RESTORATION", "NATIVE_COMPARISON_UNCONFIRMED":
		return receipt, errors.New("ECC_LINEAGE_EXECUTION_UNCONFIRMED")
	default:
		return nil, errors.New("ECC_LINEAGE_RECEIPT_INVALID")
	}
}

func validECCReceipt(r map[string]any) bool {
	if r["source_pin"] != ECCLineagePin || r["source_sha256"] != eccNativeSHA || r["native_engine"] != "ECC.findMetadataMismatches/fingerprintHookEntry" || r["native_fingerprint_bits"] != float64(48) || r["hooks_executed"] != float64(0) || r["cryptographic_identity_verified"] != false || r["scope"] != "READ_ONLY_METADATA_ALIGNMENT_NOT_COMMAND_SAFETY_OR_AUTHORIZATION" {
		return false
	}
	valid, ok := r["lineage_valid"].(bool)
	if !ok {
		return false
	}
	compared, ok := r["native_comparison_executed"].(bool)
	if !ok {
		return false
	}
	allowed := map[string]bool{"source_pin": true, "source_sha256": true, "native_engine": true, "native_fingerprint_bits": true, "hooks_executed": true, "cryptographic_identity_verified": true, "scope": true, "lineage_valid": true, "native_comparison_executed": true, "status": true, "event_count": true, "entry_count": true, "restored_identity_count": true, "mismatch_count": true, "input_snapshot_sha256": true, "baseline_source_hashes": true}
	for k := range r {
		if !allowed[k] {
			return false
		}
	}
	count := func(key string, max float64) (float64, bool) {
		v, ok := r[key].(float64)
		return v, ok && v >= 0 && v <= max && v == float64(int(v))
	}
	switch r["status"] {
	case "SOURCE_PIN_BASELINE_ALIGNED", "ALIGNED_UNATTESTED_PAIR":
		entries, eok := count("entry_count", 256)
		events, vok := count("event_count", 18)
		restored, rok := count("restored_identity_count", 256)
		hash, hok := r["input_snapshot_sha256"].(string)
		decoded, err := hex.DecodeString(hash)
		src, sok := r["baseline_source_hashes"].(map[string]any)
		if !valid || !compared || !eok || entries < 1 || !vok || events < 1 || !rok || restored != entries || r["mismatch_count"] != float64(0) || !hok || len(decoded) != 32 || err != nil || !sok || len(src) != 3 || src["scripts/lib/hooks-config.js"] != eccNativeSHA || src["hooks/hooks.json"] != "0375d4675abee59ff38a187e5df19db50b8795d962d4c735672f305094f558d9" || src["hooks/hooks.metadata.json"] != "007b44177704802855ee3ae629e0a90d61852e5ef17f5835d530ebbfe7435659" {
			return false
		}
		return r["status"] != "SOURCE_PIN_BASELINE_ALIGNED" || (entries == 24 && events == 7)
	case "DRIFT_DETECTED":
		entries, eok := count("entry_count", 256)
		events, vok := count("event_count", 18)
		issues, iok := count("mismatch_count", 2048)
		return !valid && compared && eok && entries > 0 && vok && events > 0 && iok && issues > 0
	case "INVALID_STRUCTURE", "INPUT_BOUND", "SOURCE_UNVERIFIED", "NATIVE_COMPARISON_UNCONFIRMED":
		return !valid && !compared
	case "UNCONFIRMED_METADATA_RESTORATION":
		return !valid && compared
	}
	return false
}
