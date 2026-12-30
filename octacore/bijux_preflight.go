package octacore

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
	"time"
)

const BijuxSourcePin = "f0f5f56b49f380196918c4c6910b725b2b30ab7d"
const maxBijuxJobs = 128
const maxBijuxWire = 2_000_000

// F-BIJUX-01: Octacore owns execution; Bijux owns deterministic graph proof.
// P: graph validation precedes effects, preserves job correspondence/dependencies.
// L: native graph proof must cover exactly the projection and its topological order.
// R: an unavailable or invalid configured gate rejects the whole batch before admission.
type BijuxPreflight struct {
	path, digest string
	slots        chan struct{}
	validated    atomic.Uint64
	rejected     atomic.Uint64
}
type PlanEvidence struct {
	SourcePin          string `json:"source_pin"`
	BinarySHA256       string `json:"binary_sha256"`
	PlannerContract    string `json:"planner_contract"`
	GraphFingerprint   string `json:"graph_fingerprint"`
	PlannerFingerprint string `json:"planner_fingerprint"`
	NodeID             string `json:"node_id"`
	Scope              string `json:"scope"`
}
type bijuxProof struct {
	SourcePin          string   `json:"source_pin"`
	PlannerContract    string   `json:"planner_contract"`
	GraphFingerprint   string   `json:"graph_fingerprint"`
	PlannerFingerprint string   `json:"planner_fingerprint"`
	Ordering           []string `json:"ordering"`
	Nodes              []struct {
		ID   string   `json:"id"`
		Deps []string `json:"deps"`
	} `json:"nodes"`
}

func NewBijuxPreflightFromEnv() (*BijuxPreflight, error) {
	path, digest := os.Getenv("N07_BIJUX_PREFLIGHT_BIN"), os.Getenv("N07_BIJUX_PREFLIGHT_SHA256")
	if path == "" && digest == "" {
		return nil, nil
	}
	return NewBijuxPreflight(path, digest)
}
func NewBijuxPreflight(path, digest string) (*BijuxPreflight, error) {
	if !filepath.IsAbs(path) || len(digest) != 64 {
		return nil, errors.New("Bijux preflight requires absolute trusted binary and SHA256")
	}
	decoded, err := hex.DecodeString(digest)
	if err != nil || len(decoded) != 32 {
		return nil, errors.New("invalid Bijux SHA256")
	}
	if err = checkBijuxBinary(path, strings.ToLower(digest)); err != nil {
		return nil, err
	}
	return &BijuxPreflight{path: path, digest: strings.ToLower(digest), slots: make(chan struct{}, 4)}, nil
}
func checkBijuxBinary(path, digest string) error {
	f, err := os.Open(path)
	if err != nil {
		return errors.New("Bijux binary unavailable")
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 100<<20 || st.Mode().Perm()&0111 == 0 {
		return errors.New("Bijux binary invalid")
	}
	h := sha256.New()
	if _, err = io.Copy(h, io.LimitReader(f, 100<<20)); err != nil {
		return errors.New("Bijux binary unreadable")
	}
	if hex.EncodeToString(h.Sum(nil)) != digest {
		return errors.New("Bijux binary SHA256 mismatch")
	}
	return nil
}

type bijuxBoundedBuffer struct{ bytes.Buffer }

func (b *bijuxBoundedBuffer) Write(p []byte) (int, error) {
	if b.Len()+len(p) > maxBijuxWire {
		return 0, errors.New("Bijux result exceeds limit")
	}
	return b.Buffer.Write(p)
}
func bijuxNodeID(i int) string { return fmt.Sprintf("job-%04d", i) }

func bijuxProjection(jobs []Job) ([]byte, map[string][]string, error) {
	if len(jobs) > maxBijuxJobs {
		return nil, nil, errors.New("Bijux batch exceeds 128 jobs")
	}
	seen := map[string]bool{}
	groups := map[string][]int{}
	for i, j := range jobs {
		if err := j.Validate(); err != nil {
			return nil, nil, fmt.Errorf("job %d invalid: %w", i, err)
		}
		if seen[j.JobID] {
			return nil, nil, errors.New("duplicate job identity")
		}
		seen[j.JobID] = true
		if j.ParallelGroup != nil {
			g := strings.TrimSpace(*j.ParallelGroup)
			if g != "" {
				groups[g] = append(groups[g], i)
			}
		}
	}
	nodes := make([]map[string]any, 0, len(jobs))
	edges := make([]map[string]any, 0)
	deps := make(map[string][]string, len(jobs))
	for i, j := range jobs {
		id := bijuxNodeID(i)
		inputs := make([]string, 0)
		deps[id] = []string{}
		if j.Barrier != nil && strings.TrimSpace(*j.Barrier) != "" {
			for _, p := range groups[strings.TrimSpace(*j.Barrier)] {
				if p == i {
					continue
				}
				source := bijuxNodeID(p)
				port := fmt.Sprintf("in-%04d", p)
				inputs = append(inputs, port)
				deps[id] = append(deps[id], source)
				edges = append(edges, map[string]any{"from": map[string]string{"node_id": source, "port": "out"}, "to": map[string]string{"node_id": id, "port": port}})
			}
			if len(inputs) == 0 {
				return nil, nil, fmt.Errorf("job %d barrier has no external producer", i)
			}
		}
		nodes = append(nodes, map[string]any{"id": id, "kind": "const", "inputs": inputs, "outputs": []map[string]string{{"name": "out", "path": id + "/out"}}, "params": map[string]int{"value": i}})
	}
	raw, err := json.Marshal(map[string]any{"spec": "bijux-dag/v0.1", "meta": map[string]any{"name": "soul-octacore", "owners": []string{}, "tags": []string{}}, "inputs": map[string]any{}, "nondeterminism_allowed": false, "nodes": nodes, "edges": edges})
	if err != nil {
		return nil, nil, err
	}
	if len(raw) > maxBijuxWire {
		return nil, nil, errors.New("Bijux graph exceeds byte limit")
	}
	return raw, deps, nil
}
func (b *BijuxPreflight) Status() map[string]any {
	if b == nil {
		return map[string]any{"source_pin": BijuxSourcePin, "source_path": "integrations/external/bijux-dag-runtime", "state": "OPTION_DISABLED", "scope": "PRE_EXECUTION_TOPOLOGY_ONLY"}
	}
	return map[string]any{"source_pin": BijuxSourcePin, "source_path": "integrations/external/bijux-dag-runtime", "state": "CONFIGURED", "scope": "PRE_EXECUTION_TOPOLOGY_ONLY", "validated_batches": b.validated.Load(), "rejected_batches": b.rejected.Load(), "binary_sha256": b.digest}
}
func (b *BijuxPreflight) Plan(ctx context.Context, jobs []Job) (evidence []PlanEvidence, planErr error) {
	defer func() {
		if planErr != nil {
			b.rejected.Add(1)
		} else {
			b.validated.Add(1)
		}
	}()
	raw, deps, err := bijuxProjection(jobs)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		return nil, errors.New("nil plan context")
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	select {
	case b.slots <- struct{}{}:
		defer func() { <-b.slots }()
	case <-ctx.Done():
		return nil, errors.New("Bijux plan admission timeout")
	}
	if err = checkBijuxBinary(b.path, b.digest); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, b.path)
	cmd.Env = []string{"LANG=C"}
	cmd.Stdin = bytes.NewReader(raw)
	var stdout bijuxBoundedBuffer
	cmd.Stdout = &stdout
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return nil, fmt.Errorf("native Bijux planner rejected or unavailable: %w", err)
	}
	var proof bijuxProof
	dec := json.NewDecoder(bytes.NewReader(stdout.Bytes()))
	dec.DisallowUnknownFields()
	if err = dec.Decode(&proof); err != nil {
		return nil, errors.New("Bijux proof unreadable")
	}
	var extra any
	if dec.Decode(&extra) != io.EOF {
		return nil, errors.New("unexpected extra Bijux output")
	}
	if proof.SourcePin != BijuxSourcePin || proof.PlannerContract != "bijux-dag-planner/v1" || proof.GraphFingerprint == "" || proof.PlannerFingerprint == "" || len(proof.Ordering) != len(jobs) || len(proof.Nodes) != len(jobs) {
		return nil, errors.New("Bijux proof identity/count mismatch")
	}
	ranks := map[string]int{}
	for i, id := range proof.Ordering {
		if _, ok := deps[id]; !ok {
			return nil, errors.New("Bijux order contains unknown job")
		}
		if _, ok := ranks[id]; ok {
			return nil, errors.New("duplicate Bijux ordering job")
		}
		ranks[id] = i
	}
	checked := map[string]bool{}
	for _, node := range proof.Nodes {
		expected, ok := deps[node.ID]
		if !ok || checked[node.ID] {
			return nil, errors.New("Bijux node correspondence mismatch")
		}
		checked[node.ID] = true
		actual := append([]string{}, node.Deps...)
		sort.Strings(expected)
		sort.Strings(actual)
		if !equalStrings(expected, actual) {
			return nil, errors.New("Bijux dependency correspondence mismatch")
		}
		for _, source := range actual {
			if ranks[source] >= ranks[node.ID] {
				return nil, errors.New("Bijux order violates dependency")
			}
		}
	}
	out := make([]PlanEvidence, len(jobs))
	for i := range jobs {
		out[i] = PlanEvidence{SourcePin: proof.SourcePin, BinarySHA256: b.digest, PlannerContract: proof.PlannerContract, GraphFingerprint: proof.GraphFingerprint, PlannerFingerprint: proof.PlannerFingerprint, NodeID: bijuxNodeID(i), Scope: "PRE_EXECUTION_TOPOLOGY_VALIDATED_NOT_EXECUTION_OR_AUTHORIZATION"}
	}
	return out, nil
}
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
