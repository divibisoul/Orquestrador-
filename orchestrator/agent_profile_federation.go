package orchestrator

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/divibisoul/Orquestrador-/agentarsenal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"io"
	"regexp"
	"strings"
)

const AgentProfileCatalogOperation = "agent.arsenal.profile.catalog@1.0.0"
const AgentProfileResolveOperation = "agent.arsenal.profile.resolve@1.0.0"

type profileSource struct{ Repo, Pin, License string }

var profileSources = map[string]profileSource{
	"agency-agents":       {"msitarzewski/agency-agents", "fd23acfd643df79c208da537d94a2ba7afc1fe6a", "MIT"},
	"wshobson-agents":     {"wshobson/agents", "6bd882757248cbe78282d8625b61fec169bf3045", "MIT"},
	"voltagent-subagents": {"VoltAgent/awesome-claude-code-subagents", "bb1ae62123a2025aa66124393cca74157f5e15ac", "MIT"},
	"chatdev":             {"OpenBMB/ChatDev", "464a681ba7bda869db97a50c5fa707c9a0fb57a0", "Apache-2.0"},
}

type profileCatalogInput struct {
	Source string `json:"source"`
	Offset int    `json:"offset"`
	Limit  int    `json:"limit"`
}
type profileResolveInput struct {
	Source            string `json:"source"`
	Path              string `json:"path"`
	FruitID           string `json:"fruit_id"`
	ParentCorrelation string `json:"parent_correlation_id"`
}

var profilePath = regexp.MustCompile("^[A-Za-z0-9_./-]{1,300}$")
var profileHex40 = regexp.MustCompile("^[0-9a-f]{40}$")
var profileHex64 = regexp.MustCompile("^[0-9a-f]{64}$")

func decodeProfile(raw string, v any) error {
	if len(raw) == 0 || len(raw) > 16384 {
		return errors.New("PROFILE_INPUT_BOUND")
	}
	d := json.NewDecoder(strings.NewReader(raw))
	d.DisallowUnknownFields()
	if d.Decode(v) != nil {
		return errors.New("PROFILE_INPUT_INVALID")
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return errors.New("PROFILE_INPUT_INVALID")
	}
	return nil
}
func profilePathValid(p string) bool {
	if !profilePath.MatchString(p) {
		return false
	}
	for _, s := range strings.Split(p, "/") {
		if s == "" || strings.HasPrefix(s, ".") {
			return false
		}
	}
	return true
}
func verifyProfileItem(x map[string]any, name string) error {
	allowed := map[string]bool{"source": true, "repository": true, "source_pin": true, "path": true, "kind": true, "blob_sha": true, "artifact_mode": true, "fruit_id": true, "license": true, "federation_transport": true, "next_operation": true, "execution_authorized": true, "sha256": true, "size": true, "content_returned": true, "state": true}
	for k := range x {
		if !allowed[k] {
			return errors.New("PROFILE_UNEXPECTED_ITEM_FIELD")
		}
	}
	cfg, ok := profileSources[name]
	if !ok {
		return errors.New("PROFILE_SOURCE_UNKNOWN")
	}
	get := func(k string) string { v, _ := x[k].(string); return v }
	p, blob := get("path"), get("blob_sha")
	if get("artifact_mode") != "100644" && get("artifact_mode") != "100755" {
		return errors.New("PROFILE_OBJECT_MODE_INVALID")
	}
	if get("source") != name || get("repository") != cfg.Repo || get("source_pin") != cfg.Pin || get("license") != cfg.License || !profilePathValid(p) || !profileHex40.MatchString(blob) || get("federation_transport") != "SOUL_MESH" || get("next_operation") != AgentProfileResolveOperation || x["execution_authorized"] != false {
		return errors.New("PROFILE_PROVENANCE_INVALID")
	}
	if (name == "chatdev" && get("kind") != "workflow-template") || (name != "chatdev" && get("kind") != "agent-profile") {
		return errors.New("PROFILE_KIND_INVALID")
	}
	sum := sha256.Sum256([]byte(strings.Join([]string{cfg.Repo, cfg.Pin, p, blob}, "\x00")))
	if get("fruit_id") != hex.EncodeToString(sum[:]) {
		return errors.New("PROFILE_FRUIT_INVALID")
	}
	return nil
}
func profileFederatedResult(m protocol.Message, v map[string]any, parent string) (protocol.Result, error) {
	v["federated_fruit"] = map[string]any{"contract_version": protocol.SoulMeshContractVersion, "producer": "N07", "consumer": m.Source, "correlation_id": m.CorrelationID, "next_operation": AgentProfileResolveOperation, "next_target": "N07", "transport": "SOUL_MESH", "execution_authorized": false, "fresh_authenticated_request_required": true, "caller_reported_parent_correlation_id": parent}
	raw, e := json.Marshal(v)
	if e != nil || len(raw) > 256*1024 {
		return agentArsenalError(m, errors.New("PROFILE_RESULT_BOUND"))
	}
	return protocol.Result{TraceID: m.TraceID, CorrelationID: m.CorrelationID, Source: "N07.agent-arsenal", Target: m.Source, Status: "ok", Metadata: map[string]string{"profile_json": string(raw), "scope": "PINNED_PROFILE_REFERENCES_NOT_EXECUTION"}}, nil
}
func RegisterAgentProfileOperations(e *Engine, p *agentarsenal.Proxy) error {
	if e == nil || p == nil {
		return errors.New("PROFILE_RUNTIME_UNAVAILABLE")
	}
	if err := e.Register(AgentProfileCatalogOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		fail := func(e error) (protocol.Result, error) { return agentArsenalError(m, e) }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("PROFILE_PEER_INVALID"))
		}
		var in profileCatalogInput
		if err := decodeProfile(m.Metadata["agent_profile_json"], &in); err != nil {
			return fail(err)
		}
		if _, ok := profileSources[in.Source]; !ok || in.Limit < 1 || in.Limit > 64 || in.Offset < 0 || in.Offset > 100000 {
			return fail(errors.New("PROFILE_PAGE_INVALID"))
		}
		v, err := p.ProfileCatalog(ctx, in.Source, in.Limit, in.Offset)
		if err != nil {
			return fail(err)
		}
		cfg := profileSources[in.Source]
		allowed := map[string]bool{"schema_version": true, "source": true, "repository": true, "source_pin": true, "total": true, "offset": true, "limit": true, "items": true, "state": true, "execution_authorized": true}
		for k := range v {
			if !allowed[k] {
				return fail(errors.New("PROFILE_UNEXPECTED_CATALOG_FIELD"))
			}
		}
		items, ok := v["items"].([]any)
		if !ok || len(items) > in.Limit || v["source"] != in.Source || v["source_pin"] != cfg.Pin || v["repository"] != cfg.Repo || v["execution_authorized"] != false || v["state"] != "PINNED_SOURCE_CATALOG_NOT_AGENT_EXECUTION" {
			return fail(errors.New("PROFILE_CATALOG_INVALID"))
		}
		for _, raw := range items {
			x, ok := raw.(map[string]any)
			if !ok {
				return fail(errors.New("PROFILE_ITEM_INVALID"))
			}
			if err = verifyProfileItem(x, in.Source); err != nil {
				return fail(err)
			}
		}
		return profileFederatedResult(m, v, "")
	}); err != nil {
		return err
	}
	return e.Register(AgentProfileResolveOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		fail := func(e error) (protocol.Result, error) { return agentArsenalError(m, e) }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("PROFILE_PEER_INVALID"))
		}
		var in profileResolveInput
		if err := decodeProfile(m.Metadata["agent_profile_json"], &in); err != nil {
			return fail(err)
		}
		if !profilePathValid(in.Path) || !profileHex64.MatchString(in.FruitID) || strings.TrimSpace(in.ParentCorrelation) == "" || len(in.ParentCorrelation) > 200 {
			return fail(errors.New("PROFILE_RESOLVE_INPUT_INVALID"))
		}
		v, err := p.ProfileResolve(ctx, in.Source, in.Path, in.FruitID)
		if err != nil {
			return fail(err)
		}
		if err = verifyProfileItem(v, in.Source); err != nil {
			return fail(err)
		}
		sha, _ := v["sha256"].(string)
		size, ok := v["size"].(float64)
		if v["path"] != in.Path || v["fruit_id"] != in.FruitID || v["content_returned"] != false || v["state"] != "PINNED_ARTIFACT_VERIFIED_NOT_ACTIVATED" || !profileHex64.MatchString(sha) || !ok || size < 0 || size > 65536 || size != float64(int(size)) {
			return fail(fmt.Errorf("PROFILE_RESOLVE_RECEIPT_INVALID"))
		}
		return profileFederatedResult(m, v, in.ParentCorrelation)
	})
}
