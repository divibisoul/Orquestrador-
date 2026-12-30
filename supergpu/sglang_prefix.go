package supergpu

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const SGLangSourcePin = "65f759144d192671af5301568113e38686999871"
const sglangSourceFile = "python/sglang/srt/mem_cache/radix_cache.py"
const sglangSourceSHA = "b0ca823c2b8a4358293a5aceae9c58f186aded862b06377a8438bfaa2a45d2a1"
const sglangBridgeSHA = "1d318d8af9ac31734dd051b3c0e04e127bd072828093f737234f77ec796bde4a"
const sglangScope = "CALLER_SUPPLIED_SAME_IDENTITY_TOKEN_PREFIX_NOT_KV_CACHE_HIT"

type SGLangKey struct {
	Tokens    []int64 `json:"tokens"`
	Namespace string  `json:"namespace"`
	Tokenizer string  `json:"tokenizer"`
	CacheSalt string  `json:"cache_salt"`
}
type SGLangPrefixRequest struct {
	Left     SGLangKey `json:"left"`
	Right    SGLangKey `json:"right"`
	PageSize int       `json:"page_size"`
	Bigram   bool      `json:"bigram"`
}
type SGLangPrefixReceipt struct {
	Pin                string `json:"source_pin"`
	SHA                string `json:"source_sha256"`
	Engine             string `json:"native_engine"`
	Scope              string `json:"scope"`
	LeftUnits          int    `json:"left_logical_units"`
	RightUnits         int    `json:"right_logical_units"`
	Common             int    `json:"common_logical_units"`
	Aligned            int    `json:"page_aligned_units"`
	PageSize           int    `json:"page_size"`
	Bigram             bool   `json:"bigram"`
	IdentityComparable bool   `json:"caller_identity_comparable"`
	KVAccessed         bool   `json:"kv_cache_accessed"`
	RoutingChanged     bool   `json:"routing_changed"`
	TokensReturned     bool   `json:"token_ids_returned"`
}
type SGLangPrefix struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewSGLangPrefix(python, bridge, source string) *SGLangPrefix {
	return &SGLangPrefix{python, bridge, source, make(chan struct{}, 2)}
}
func NewSGLangPrefixFromEnv() *SGLangPrefix {
	return NewSGLangPrefix(os.Getenv("N07_SGLANG_PYTHON"), os.Getenv("N07_SGLANG_BRIDGE"), os.Getenv("N07_SGLANG_SOURCE"))
}
func (a *SGLangPrefix) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("SGLANG_BRIDGE_UNCONFIGURED")
	}
	if _, err := pinNativeBytes(filepath.Join(a.source, sglangSourceFile), sglangSourceSHA, 1<<20, "SGLANG_SOURCE_UNVERIFIED"); err != nil {
		return nil, err
	}
	return pinNativeBytes(a.bridge, sglangBridgeSHA, 65536, "SGLANG_BRIDGE_UNVERIFIED")
}
func (a *SGLangPrefix) Configured() bool { _, err := a.verified(); return err == nil }
func validateSGLang(r SGLangPrefixRequest) error {
	if r.PageSize < 1 || r.PageSize > 64 {
		return errors.New("SGLANG_PAGE_INVALID")
	}
	for _, k := range []SGLangKey{r.Left, r.Right} {
		if len(k.Tokens) < 1 || len(k.Tokens) > 4096 {
			return errors.New("SGLANG_TOKENS_INVALID")
		}
		for _, v := range k.Tokens {
			if v < 0 || v > 2147483647 {
				return errors.New("SGLANG_TOKENS_INVALID")
			}
		}
		for _, v := range []string{k.Namespace, k.Tokenizer, k.CacheSalt} {
			if strings.TrimSpace(v) == "" || len(v) > 128 {
				return errors.New("SGLANG_IDENTITY_INVALID")
			}
		}
	}
	if r.Left.Namespace != r.Right.Namespace || r.Left.Tokenizer != r.Right.Tokenizer || r.Left.CacheSalt != r.Right.CacheSalt {
		return errors.New("SGLANG_IDENTITY_MISMATCH")
	}
	return nil
}
func verifySGLang(v SGLangPrefixReceipt, r SGLangPrefixRequest) bool {
	n := 0
	for n < len(r.Left.Tokens) && n < len(r.Right.Tokens) && r.Left.Tokens[n] == r.Right.Tokens[n] {
		n++
	}
	l, h := len(r.Left.Tokens), len(r.Right.Tokens)
	if r.Bigram {
		l--
		h--
		if n > 0 {
			n--
		}
	}
	return v.Pin == SGLangSourcePin && v.SHA == sglangSourceSHA && v.Engine == "SGLang.RadixKey.match" && v.Scope == sglangScope && v.LeftUnits == l && v.RightUnits == h && v.Common == n && v.Aligned == (n/r.PageSize)*r.PageSize && v.PageSize == r.PageSize && v.Bigram == r.Bigram && v.IdentityComparable && !v.KVAccessed && !v.RoutingChanged && !v.TokensReturned
}

type sglangOutput struct{ b bytes.Buffer }

func (o *sglangOutput) Write(p []byte) (int, error) {
	if len(p) > 8192-o.b.Len() {
		return 0, errors.New("SGLANG_OUTPUT_BOUND")
	}
	return o.b.Write(p)
}
func (a *SGLangPrefix) Audit(ctx context.Context, r SGLangPrefixRequest) (SGLangPrefixReceipt, error) {
	var receipt SGLangPrefixReceipt
	if err := validateSGLang(r); err != nil {
		return receipt, err
	}
	if ctx == nil {
		return receipt, errors.New("SGLANG_CONTEXT_REQUIRED")
	}
	bridge, err := a.verified()
	if err != nil {
		return receipt, err
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return receipt, errors.New("SGLANG_BUSY")
	}
	raw, err := json.Marshal(r)
	if err != nil || len(raw) > 131072 {
		return receipt, errors.New("SGLANG_INPUT_BOUND")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &sglangOutput{}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if err = cmd.Run(); err != nil {
		return receipt, errors.New("SGLANG_NATIVE_UNCONFIRMED")
	}
	if err = json.Unmarshal(out.b.Bytes(), &receipt); err != nil || !verifySGLang(receipt, r) {
		return SGLangPrefixReceipt{}, errors.New("SGLANG_RECEIPT_INVALID")
	}
	return receipt, nil
}
