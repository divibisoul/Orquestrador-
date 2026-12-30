package mesh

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
	"strings"
	"time"
)

const MyceliumBridgeSHA = "f511c67328cfc9e84d4889b77b2302fede9e726cb462ad80100beb0e5ed8d47d"
const myceliumPin = "26156b5e9f169e74c73848908ad5e3bad76cd6fa"
const myceliumSourceDigest = "de038ad41c32609b6f5e9a9a0dfb738baa5e1843ffb5336854e717446cda9583"

type myceliumWindow struct {
	python, bridge, digest, source string
	slots                          chan struct{}
}
type myceliumProof struct {
	Pin       string  `json:"pin"`
	Digest    string  `json:"digest"`
	Fraction  float64 `json:"fraction"`
	Freshness string  `json:"freshness"`
	State     string  `json:"state"`
}

func newMyceliumWindow() *myceliumWindow {
	p, b, d, s := os.Getenv("N07_MYCELIUM_PYTHON"), os.Getenv("N07_MYCELIUM_BRIDGE"), os.Getenv("N07_MYCELIUM_BRIDGE_SHA256"), os.Getenv("N07_MYCELIUM_SOURCE")
	if p == "" && b == "" && d == "" && s == "" {
		return nil
	}
	// Invalid optional setup is not a startup failure. It forces a fresh
	// authenticated discovery rather than reusing an unconfirmed observation.
	return &myceliumWindow{p, b, d, s, make(chan struct{}, 2)}
}
func (m *myceliumWindow) bridgeBytes() ([]byte, error) {
	if m == nil || !filepath.IsAbs(m.python) || !filepath.IsAbs(m.bridge) || !filepath.IsAbs(m.source) || strings.ToLower(m.digest) != MyceliumBridgeSHA {
		return nil, errors.New("Mycelium configuration unconfirmed")
	}
	f, err := os.Open(m.bridge)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 32768 {
		return nil, errors.New("Mycelium bridge invalid")
	}
	b, err := io.ReadAll(io.LimitReader(f, 32769))
	if err != nil || len(b) > 32768 {
		return nil, errors.New("Mycelium bridge unreadable")
	}
	h := sha256.Sum256(b)
	if hex.EncodeToString(h[:]) != MyceliumBridgeSHA {
		return nil, errors.New("Mycelium bridge digest mismatch")
	}
	return b, nil
}

type myceliumOutput struct{ buffer bytes.Buffer }

func (o *myceliumOutput) Write(data []byte) (int, error) {
	if len(data) > 4096-o.buffer.Len() {
		return 0, errors.New("Mycelium proof exceeds output bound")
	}
	return o.buffer.Write(data)
}
func (m *myceliumWindow) proof(ctx context.Context, start, end, now time.Time) (myceliumProof, error) {
	var proof myceliumProof
	if m == nil || ctx == nil || end.Sub(start) <= 0 || now.Before(start) {
		return proof, errors.New("Mycelium observation invalid or disabled")
	}
	select {
	case m.slots <- struct{}{}:
		defer func() { <-m.slots }()
	default:
		return proof, errors.New("Mycelium observation busy")
	}
	b, err := m.bridgeBytes()
	if err != nil {
		return proof, err
	}
	ctx, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
	defer cancel()
	input, _ := json.Marshal(map[string]string{"start": start.UTC().Format(time.RFC3339Nano), "end": end.UTC().Format(time.RFC3339Nano), "now": now.UTC().Format(time.RFC3339Nano)})
	cmd := exec.CommandContext(ctx, m.python, "-I", "-B", "-c", string(b), m.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	cmd.Stdin = bytes.NewReader(input)
	var out myceliumOutput
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	err = cmd.Run()
	if err != nil {
		return proof, errors.New("Mycelium native observation unavailable")
	}
	if json.Unmarshal(out.buffer.Bytes(), &proof) != nil || proof.Pin != myceliumPin || proof.Digest != myceliumSourceDigest || math.IsNaN(proof.Fraction) || math.IsInf(proof.Fraction, 0) || proof.Fraction < 0 {
		return proof, errors.New("Mycelium proof invalid")
	}
	expectedFraction := float64(now.Sub(start)) / float64(end.Sub(start))
	tolerance := math.Max(1e-6, float64(4*time.Microsecond)/float64(end.Sub(start)))
	if math.Abs(proof.Fraction-expectedFraction) > tolerance {
		return proof, errors.New("Mycelium fraction does not match observed window")
	}
	expected := "fresh"
	state := "held"
	if proof.Fraction >= 1 {
		expected = "expired"
		state = "expired"
	} else if proof.Fraction >= .5 {
		expected = "stale"
	}
	if proof.Freshness != expected || proof.State != state {
		return proof, errors.New("Mycelium proof inconsistent")
	}
	return proof, nil
}
