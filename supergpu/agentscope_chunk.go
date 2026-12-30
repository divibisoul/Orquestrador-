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
	"reflect"
	"regexp"
	"sort"
	"time"
	"unicode/utf8"
)

const AgentScopePin = "72f3f6fa0b2fc38b8517f408ab616f0f2bd229e6"
const agentScopeChunkFile = "src/agentscope/rag/_chunker/_approx_token_chunker.py"
const agentScopeChunkSHA = "b0184e3b4ca98aa518f5e01f078fab9b1abd924a9c85255dfd8d59d59502a34d"
const agentScopeChunkBridgeSHA = "4cad18b2cee4cc449690dc3224f61cc2d6dfddb0b1beda0508b28bab1adbd1a2"

type AgentScopeSpan struct {
	SectionID    string `json:"section_id"`
	Start        int    `json:"start"`
	End          int    `json:"end"`
	ApproxTokens int    `json:"approx_tokens"`
}
type AgentScopeChunkReceipt struct {
	Pin               string           `json:"source_pin"`
	SHA               string           `json:"source_sha256"`
	Engine            string           `json:"native_engine"`
	Scope             string           `json:"scope"`
	ChunkSize         int              `json:"chunk_size"`
	Overlap           int              `json:"overlap"`
	Sections          int              `json:"section_count"`
	InputBytes        int              `json:"input_bytes"`
	Chunks            []AgentScopeSpan `json:"chunks"`
	CoverageVerified  bool             `json:"coverage_verified"`
	Approximate       bool             `json:"approximate_not_tokenizer"`
	EmbeddingExecuted bool             `json:"embedding_executed"`
	Persisted         bool             `json:"persisted"`
	ContentReturned   bool             `json:"content_returned"`
}
type AgentScopeChunk struct {
	python, bridge, source string
	slots                  chan struct{}
}

func NewAgentScopeChunk(python, bridge, source string) *AgentScopeChunk {
	return &AgentScopeChunk{python, bridge, source, make(chan struct{}, 2)}
}
func NewAgentScopeChunkFromEnv() *AgentScopeChunk {
	return NewAgentScopeChunk(os.Getenv("N07_AGENTSCOPE_PYTHON"), os.Getenv("N07_AGENTSCOPE_BRIDGE"), os.Getenv("N07_AGENTSCOPE_SOURCE"))
}
func (a *AgentScopeChunk) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("AGENTSCOPE_NOT_CONFIGURED")
	}
	if _, e := pinNativeBytes(filepath.Join(a.source, agentScopeChunkFile), agentScopeChunkSHA, 65536, "AGENTSCOPE_SOURCE_UNVERIFIED"); e != nil {
		return nil, e
	}
	return pinNativeBytes(a.bridge, agentScopeChunkBridgeSHA, 65536, "AGENTSCOPE_BRIDGE_UNVERIFIED")
}
func (a *AgentScopeChunk) Configured() bool { _, e := a.verified(); return e == nil }

var agentScopeID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")

func expectedAgentScope(raw []byte) (AgentScopeChunkReceipt, error) {
	fail := func() (AgentScopeChunkReceipt, error) {
		return AgentScopeChunkReceipt{}, errors.New("AGENTSCOPE_INPUT_INVALID")
	}
	var in struct {
		Sections []struct {
			ID   string `json:"id"`
			Text string `json:"text"`
		} `json:"sections"`
		Size    int  `json:"chunk_size"`
		Overlap *int `json:"overlap"`
	}
	if len(raw) > 32768 || strictJSON(raw, &in) != nil || len(in.Sections) < 1 || len(in.Sections) > 8 || in.Size < 1 || in.Size > 1024 || in.Overlap == nil || *in.Overlap < 0 || *in.Overlap >= in.Size {
		return fail()
	}
	r := AgentScopeChunkReceipt{Pin: AgentScopePin, SHA: agentScopeChunkSHA, Engine: "AgentScope.ApproxTokenChunker._split_text", Scope: "CALLER_SECTION_UTF8_CHUNK_PROJECTION_ONLY", ChunkSize: in.Size, Overlap: *in.Overlap, Sections: len(in.Sections), Chunks: []AgentScopeSpan{}, CoverageVerified: true, Approximate: true}
	seen := map[string]bool{}
	for _, s := range in.Sections {
		if !agentScopeID.MatchString(s.ID) || seen[s.ID] || s.Text == "" || !utf8.ValidString(s.Text) {
			return fail()
		}
		seen[s.ID] = true
		r.InputBytes += len(s.Text)
		if r.InputBytes > 8192 {
			return fail()
		}
		offsets := []int{}
		for i := range s.Text {
			offsets = append(offsets, i)
		}
		offsets = append(offsets, len(s.Text))
		last := len(offsets) - 1
		add := func(start, end int) {
			r.Chunks = append(r.Chunks, AgentScopeSpan{s.ID, offsets[start], offsets[end], (offsets[end] - offsets[start]) / 4})
		}
		if len(s.Text)/4 <= in.Size {
			add(0, last)
		} else {
			for start := 0; start < last; {
				end := sort.Search(len(offsets), func(i int) bool { return offsets[i] > offsets[start]+in.Size*4 }) - 1
				if end <= start {
					end = start + 1
				}
				add(start, end)
				if len(r.Chunks) > 128 {
					return fail()
				}
				if end == last {
					break
				}
				next := sort.Search(len(offsets), func(i int) bool { return offsets[i] > offsets[end]-*in.Overlap*4 }) - 1
				if next <= start {
					next = start + 1
				}
				start = next
			}
		}
		if len(r.Chunks) > 128 {
			return fail()
		}
	}
	return r, nil
}
func (a *AgentScopeChunk) Audit(ctx context.Context, raw json.RawMessage) (AgentScopeChunkReceipt, error) {
	var result AgentScopeChunkReceipt
	if ctx == nil {
		return result, errors.New("AGENTSCOPE_CONTEXT_REQUIRED")
	}
	expected, e := expectedAgentScope(raw)
	if e != nil {
		return result, e
	}
	bridge, e := a.verified()
	if e != nil {
		return result, e
	}
	select {
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	default:
		return result, errors.New("AGENTSCOPE_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &nativeBoundedOutput{limit: 32768}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("AGENTSCOPE_NATIVE_UNCONFIRMED")
	}
	if strictJSON(out.b.Bytes(), &result) != nil || !reflect.DeepEqual(result, expected) {
		return AgentScopeChunkReceipt{}, errors.New("AGENTSCOPE_RECEIPT_INVALID")
	}
	return result, nil
}
