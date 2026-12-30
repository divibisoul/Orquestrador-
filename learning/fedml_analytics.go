package learning

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const fedmlPin = "03e11dfee69a458a9820ec4e05b531a5f935eb2b"
const fedmlSourceSHA = "7530a456920ca75333a5920d511489abcf2e0cfeaa610d208563c4e36c3ad768"
const fedmlMaxGroups = 256
const fedmlMaxCount = uint64(1 << 53)
const fedmlMaxOutput = 4096

type FedMLAnalytics struct {
	python, bridge, digest, source string
	slots                          chan struct{}
}
type FedMLGroup struct {
	Route             string `json:"route,omitempty"`
	RouteSHA256       string `json:"route_sha256"`
	RouteLabelOmitted bool   `json:"route_label_omitted,omitempty"`
	Attempts          uint64 `json:"attempts"`
	PositiveRewards   uint64 `json:"positive_rewards"`
	Status            string `json:"status"`
}
type FedMLReport struct {
	Status               string       `json:"status"`
	SourcePin            string       `json:"source_pin"`
	SourceSHA256         string       `json:"source_sha256"`
	Scope                string       `json:"scope"`
	GroupCount           int          `json:"group_count"`
	IncludedGroups       int          `json:"included_groups"`
	OmittedGroups        int          `json:"omitted_groups"`
	Groups               []FedMLGroup `json:"groups"`
	Attempts             uint64       `json:"attempts"`
	PositiveRewards      uint64       `json:"positive_rewards"`
	WeightedPositiveRate *float64     `json:"weighted_positive_rate,omitempty"`
	EqualGroupMean       *float64     `json:"equal_group_mean,omitempty"`
	NativePartitions     int          `json:"native_partitions,omitempty"`
}

func NewFedMLAnalyticsFromEnv() *FedMLAnalytics {
	p, b, d, s := os.Getenv("N07_FEDML_PYTHON"), os.Getenv("N07_FEDML_BRIDGE"), os.Getenv("N07_FEDML_BRIDGE_SHA256"), os.Getenv("N07_FEDML_SOURCE")
	if p == "" && b == "" && d == "" && s == "" {
		return nil
	}
	return &FedMLAnalytics{p, b, d, s, make(chan struct{}, 2)}
}

type fedmlOutputBuffer struct{ buffer bytes.Buffer }

func (b *fedmlOutputBuffer) Write(p []byte) (int, error) {
	if len(p) > fedmlMaxOutput-b.buffer.Len() {
		return 0, errors.New("FedML proof exceeds output bound")
	}
	return b.buffer.Write(p)
}

func (a *FedMLAnalytics) trustedBridge() ([]byte, bool) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) || len(a.digest) != 64 {
		return nil, false
	}
	f, err := os.Stat(a.bridge)
	if err != nil || !f.Mode().IsRegular() || f.Size() > 32768 {
		return nil, false
	}
	file, err := os.Open(a.bridge)
	if err != nil {
		return nil, false
	}
	defer file.Close()
	b, err := io.ReadAll(io.LimitReader(file, 32769))
	if err != nil || len(b) > 32768 {
		return nil, false
	}
	h := sha256.Sum256(b)
	return b, hex.EncodeToString(h[:]) == strings.ToLower(a.digest)
}
func (a *FedMLAnalytics) Audit(ctx context.Context, snap Snapshot) FedMLReport {
	r := FedMLReport{Status: "UNCONFIRMED", SourcePin: fedmlPin, SourceSHA256: fedmlSourceSHA, Scope: "RECORDED_ROUTE_POSITIVE_REWARDS_NOT_GLOBAL_RELIABILITY_OR_FEDERATED_MODEL_TRAINING", GroupCount: len(snap.Routes), Groups: []FedMLGroup{}}
	if a == nil {
		r.Status = "OPTION_DISABLED"
		return r
	}
	if snap.LearnedRoutes != len(snap.Routes) {
		r.Status = "INCONSISTENT_SNAPSHOT"
		return r
	}
	if len(snap.Routes) == 0 {
		r.Status = "EMPTY_NO_OBSERVATION"
		return r
	}
	if len(snap.Routes) > fedmlMaxGroups {
		r.OmittedGroups = len(snap.Routes)
		r.Status = "PARTIAL_NO_AGGREGATE"
		return r
	}
	keys := make([]string, 0, len(snap.Routes))
	for k := range snap.Routes {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	rows := make([][2]uint64, 0, len(keys))
	mean := 0.0
	for _, k := range keys {
		s := snap.Routes[k]
		keyDigest := sha256.Sum256([]byte(k))
		g := FedMLGroup{RouteSHA256: hex.EncodeToString(keyDigest[:]), RouteLabelOmitted: true, Attempts: s.Attempts, PositiveRewards: s.Successes, Status: "INCLUDED"}
		if s.Attempts == 0 || s.Successes > s.Attempts || s.Attempts > fedmlMaxCount || r.Attempts > fedmlMaxCount-s.Attempts {
			g.Status = "INVALID_OR_COUNT_BOUND"
			r.Groups = append(r.Groups, g)
			continue
		}
		rows = append(rows, [2]uint64{s.Attempts, s.Successes})
		r.Attempts += s.Attempts
		r.PositiveRewards += s.Successes
		mean += float64(s.Successes) / float64(s.Attempts)
		r.Groups = append(r.Groups, g)
	}
	r.IncludedGroups = len(rows)
	if len(rows) == 0 || r.OmittedGroups > 0 || len(rows) != len(keys) {
		r.Status = "PARTIAL_NO_AGGREGATE"
		return r
	}
	if ctx == nil {
		return r
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		r.Status = "UNCONFIRMED_BUSY"
		return r
	}
	bridge, ok := a.trustedBridge()
	if !ok {
		return r
	}
	raw, err := json.Marshal(rows)
	if err != nil || len(raw) > 32768 {
		return r
	}
	ctx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdin = bytes.NewReader(raw)
	var out fedmlOutputBuffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	err = cmd.Run()
	if err != nil {
		return r
	}
	var proof struct {
		Pin        string   `json:"source_pin"`
		SHA        string   `json:"source_sha256"`
		Count      uint64   `json:"sample_count"`
		Rate       *float64 `json:"weighted_rate"`
		Partitions int      `json:"partitions"`
	}
	expectedPartitions := 1
	if len(rows) > 1 {
		expectedPartitions = 2
	}
	if json.Unmarshal(out.buffer.Bytes(), &proof) != nil || proof.Pin != fedmlPin || proof.SHA != fedmlSourceSHA || proof.Count != r.Attempts || proof.Rate == nil || math.IsNaN(*proof.Rate) || math.IsInf(*proof.Rate, 0) || *proof.Rate < 0 || *proof.Rate > 1 || proof.Partitions != expectedPartitions {
		return r
	}
	independent := float64(r.PositiveRewards) / float64(r.Attempts)
	if math.Abs(independent-*proof.Rate) > 1e-12 {
		return r
	}
	equal := mean / float64(len(rows))
	r.WeightedPositiveRate = proof.Rate
	r.EqualGroupMean = &equal
	r.NativePartitions = proof.Partitions
	r.Status = "VERIFIED"
	return r
}
