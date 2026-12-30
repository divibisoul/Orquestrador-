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
	"strings"
	"time"
)

const LettaArchivePin = "56ba9c25552605eec89de8ed3dc6394b625c1993"
const LettaCatalogPin = "5bcdd177d70fa2b31a754cfcd801e77b2e1ab16a"
const lettaCatalogSHA = "1d624e8fd383c1198c8d42da87b055d591a5760e19607692eb46bbbfe2a58f03"
const lettaArchiveBridgeSHA = "e037681e966034e35559f4b6b26dc4043a21fa318a7e7c64c8443a09bba80ab6"

var lettaArchiveFiles = map[string]string{"letta/services/memory_repo/path_mapping.py": "36073e3920897dd24577149020cebe2b1f4d264572a9fd278cfd1a1a58335728", "letta/services/memory_repo/block_markdown.py": "392b2b73b5f4540386b7d5c7cd93dd48d899cc04793638708e1b0d2f96f0235d"}

type LettaArchiveReceipt struct {
	ArchivePin           string            `json:"archive_pin"`
	CatalogPin           string            `json:"catalog_documentation_pin"`
	CatalogSHA           string            `json:"catalog_readme_sha256"`
	SHA                  map[string]string `json:"source_sha256"`
	YAMLVersion          string            `json:"yaml_version"`
	Engine               string            `json:"native_engine"`
	Scope                string            `json:"scope"`
	State                string            `json:"state"`
	Label                string            `json:"label"`
	BodyBytes            int               `json:"body_bytes"`
	Fields               []string          `json:"frontmatter_fields"`
	ReadOnly             bool              `json:"read_only"`
	Persisted            bool              `json:"persisted"`
	AuthorityTransferred bool              `json:"authority_transferred"`
	ContentReturned      bool              `json:"content_returned"`
	LiveServer           bool              `json:"live_server"`
}
type LettaArchive struct {
	python, bridge, source, catalog string
	slots                           chan struct{}
}

func NewLettaArchive(python, bridge, source string) *LettaArchive {
	return &LettaArchive{python, bridge, source, filepath.Join(filepath.Dir(source), "letta"), make(chan struct{}, 2)}
}
func NewLettaArchiveFromEnv() *LettaArchive {
	a := NewLettaArchive(os.Getenv("N07_LETTA_ARCHIVE_PYTHON"), os.Getenv("N07_LETTA_ARCHIVE_BRIDGE"), os.Getenv("N07_LETTA_ARCHIVE_SOURCE"))
	if x := os.Getenv("N07_LETTA_CATALOG_SOURCE"); x != "" {
		a.catalog = x
	}
	return a
}
func (a *LettaArchive) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.python) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) || !filepath.IsAbs(a.catalog) {
		return nil, errors.New("LETTA_ARCHIVE_NOT_CONFIGURED")
	}
	for p, sha := range lettaArchiveFiles {
		if _, e := pinNativeBytes(filepath.Join(a.source, p), sha, 1<<20, "LETTA_ARCHIVE_SOURCE_UNVERIFIED"); e != nil {
			return nil, e
		}
	}
	if _, e := pinNativeBytes(filepath.Join(a.catalog, "README.md"), lettaCatalogSHA, 65536, "LETTA_CATALOG_DOCUMENTATION_UNVERIFIED"); e != nil {
		return nil, e
	}
	return pinNativeBytes(a.bridge, lettaArchiveBridgeSHA, 65536, "LETTA_ARCHIVE_BRIDGE_UNVERIFIED")
}
func (a *LettaArchive) Configured() bool { _, e := a.verified(); return e == nil }

var lettaSegment = regexp.MustCompile("^[A-Za-z0-9_-][A-Za-z0-9_.-]{0,127}$")

func validateLettaProjection(raw []byte) (string, int, bool, error) {
	fail := func() (string, int, bool, error) { return "", 0, false, errors.New("LETTA_ARCHIVE_INPUT_INVALID") }
	var in struct {
		Path    string  `json:"path"`
		Content *string `json:"content"`
	}
	if len(raw) > 32768 || strictJSON(raw, &in) != nil || len(in.Path) < 1 || len(in.Path) > 256 || in.Content == nil || len(*in.Content) > 8192 {
		return fail()
	}
	parts := strings.Split(in.Path, "/")
	for _, s := range parts {
		if !lettaSegment.MatchString(s) || s == "." || s == ".." {
			return fail()
		}
	}
	if !strings.HasSuffix(in.Path, ".md") {
		return "", 0, false, nil
	}
	label := strings.TrimSuffix(in.Path, ".md")
	if strings.HasPrefix(in.Path, "skills/") {
		if len(parts) != 3 || parts[2] != "SKILL.md" {
			return "", 0, false, nil
		}
		label = "skills/" + parts[1]
	}
	content := *in.Content
	if strings.HasPrefix(content, "---\n") {
		end := strings.Index(content[4:], "\n---\n")
		if end < 0 {
			return fail()
		}
		return label, len(content[4+end+5:]), true, nil
	}
	return label, len(content), false, nil
}
func verifyLettaReceipt(r LettaArchiveReceipt, label string, n int, front bool) bool {
	if r.ArchivePin != LettaArchivePin || r.CatalogPin != LettaCatalogPin || r.CatalogSHA != lettaCatalogSHA || !reflect.DeepEqual(r.SHA, lettaArchiveFiles) || r.YAMLVersion != "6.0.2" || r.Engine != "Letta.memory_block_label_from_markdown_path+parse_block_markdown" || r.Scope != "CALLER_VIRTUAL_MARKDOWN_PROJECTION_ONLY" || r.Label != label || r.BodyBytes != n || r.Persisted || r.AuthorityTransferred || r.ContentReturned || r.LiveServer || r.Fields == nil {
		return false
	}
	if label == "" {
		return r.State == "IGNORED_BY_NATIVE_MAPPING" && n == 0 && len(r.Fields) == 0 && !r.ReadOnly
	}
	if r.State != "ARCHIVE_NATIVE_PROJECTION_VERIFIED" || !sort.StringsAreSorted(r.Fields) || !front && len(r.Fields) != 0 {
		return false
	}
	seen := map[string]bool{}
	for _, f := range r.Fields {
		if seen[f] {
			return false
		}
		seen[f] = true
		switch f {
		case "description", "limit", "read_only", "metadata":
		default:
			return false
		}
	}
	return !r.ReadOnly || seen["read_only"]
}
func (a *LettaArchive) Audit(ctx context.Context, raw json.RawMessage) (LettaArchiveReceipt, error) {
	var result LettaArchiveReceipt
	if ctx == nil {
		return result, errors.New("LETTA_ARCHIVE_CONTEXT_REQUIRED")
	}
	label, n, front, e := validateLettaProjection(raw)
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
		return result, errors.New("LETTA_ARCHIVE_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.python, "-I", "-B", "-c", string(bridge), a.source, a.catalog)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &nativeBoundedOutput{limit: 8192}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("LETTA_ARCHIVE_PROJECTION_UNCONFIRMED")
	}
	if strictJSON(out.b.Bytes(), &result) != nil || !verifyLettaReceipt(result, label, n, front) {
		return LettaArchiveReceipt{}, errors.New("LETTA_ARCHIVE_RECEIPT_INVALID")
	}
	return result, nil
}
