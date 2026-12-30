package orchestrator

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/divibisoul/Orquestrador-/agentarsenal"
	"github.com/divibisoul/Orquestrador-/protocol"
	"strings"
)

const AgentProfileAffinityOperation = "agent.arsenal.profile.affinity@1.0.0"

//go:embed profile_affinity_registry.json
var reviewedProfileAffinity []byte

type profileDualRelation struct {
	Receives                    string `json:"receives"`
	Returns                     string `json:"returns"`
	Fruit                       string `json:"fruit"`
	Transport                   string `json:"transport"`
	FreshAuthenticationRequired bool   `json:"fresh_authentication_required"`
}
type profileAffinityEntry struct {
	Owner               string              `json:"owner"`
	Source              string              `json:"source"`
	Repo                string              `json:"repo"`
	Pin                 string              `json:"pin"`
	Path                string              `json:"path"`
	Blob                string              `json:"blob"`
	SHA                 string              `json:"sha256"`
	FruitID             string              `json:"fruit_id"`
	Relationship        string              `json:"relationship"`
	Dual                profileDualRelation `json:"dual_relation"`
	Foundation          string              `json:"foundation"`
	Principle           string              `json:"principle"`
	Law                 string              `json:"law"`
	Rule                string              `json:"rule"`
	State               string              `json:"state"`
	AntiImmunity        string              `json:"anti_immunity"`
	AutoEvolution       string              `json:"auto_evolution"`
	ExecutionAuthorized bool                `json:"execution_authorized"`
}

func loadProfileAffinities() (map[string]profileAffinityEntry, error) {
	var registry struct {
		Schema  string                 `json:"schema_version"`
		Entries []profileAffinityEntry `json:"entries"`
	}
	fail := func() (map[string]profileAffinityEntry, error) {
		return nil, errors.New("PROFILE_AFFINITY_REGISTRY_INVALID")
	}
	if json.Unmarshal(reviewedProfileAffinity, &registry) != nil || registry.Schema != "1.0.0" || len(registry.Entries) == 0 || len(registry.Entries) > 1024 {
		return fail()
	}
	rows := map[string]profileAffinityEntry{}
	for _, v := range registry.Entries {
		cfg, ok := profileSources[v.Source]
		if !ok || cfg.Repo != v.Repo || cfg.Pin != v.Pin || !profilePathValid(v.Path) || !profileHex40.MatchString(v.Blob) || !profileHex64.MatchString(v.SHA) || !profileHex64.MatchString(v.FruitID) || v.ExecutionAuthorized {
			return fail()
		}
		if !isFederatedNucleus(v.Owner) && v.Owner != "N07" && v.Owner != "SARA" && v.Owner != "JEV" {
			return fail()
		}
		if v.State != "REVIEWED_FUNCTIONAL_AFFINITY_NOT_ACTIVATED" && v.State != "BLOCKED_TEMPLATE_TOOL_CONFLICT" {
			return fail()
		}
		sum := sha256.Sum256([]byte(strings.Join([]string{v.Repo, v.Pin, v.Path, v.Blob}, "\x00")))
		if hex.EncodeToString(sum[:]) != v.FruitID {
			return fail()
		}
		if _, exists := rows[v.FruitID]; exists {
			return fail()
		}
		for _, s := range []string{v.Relationship, v.Foundation, v.Principle, v.Law, v.Rule, v.AntiImmunity, v.AutoEvolution, v.Dual.Receives, v.Dual.Returns, v.Dual.Fruit} {
			if strings.TrimSpace(s) == "" || len(s) > 4096 {
				return fail()
			}
		}
		if v.Dual.Transport != "SOUL_MESH" || !v.Dual.FreshAuthenticationRequired {
			return fail()
		}
		rows[v.FruitID] = v
	}
	return rows, nil
}
func RegisterProfileAffinity(e *Engine, p *agentarsenal.Proxy) error {
	if e == nil || p == nil {
		return errors.New("PROFILE_AFFINITY_RUNTIME_UNAVAILABLE")
	}
	entries, err := loadProfileAffinities()
	if err != nil {
		return err
	}
	return e.Register(AgentProfileAffinityOperation, func(ctx context.Context, m protocol.Message) (protocol.Result, error) {
		fail := func(e error) (protocol.Result, error) { return agentArsenalError(m, e) }
		if !isFederatedNucleus(m.Source) {
			return fail(errors.New("PROFILE_PEER_INVALID"))
		}
		var in profileResolveInput
		if err := decodeProfile(m.Metadata["agent_profile_json"], &in); err != nil {
			return fail(err)
		}
		if !profileHex64.MatchString(in.FruitID) || strings.TrimSpace(in.ParentCorrelation) == "" || len(in.ParentCorrelation) > 200 {
			return fail(errors.New("PROFILE_AFFINITY_INPUT_INVALID"))
		}
		row, ok := entries[in.FruitID]
		if !ok || row.Source != in.Source || row.Path != in.Path {
			return fail(errors.New("PROFILE_AFFINITY_NOT_REVIEWED"))
		}
		v, err := p.ProfileResolve(ctx, in.Source, in.Path, in.FruitID)
		if err != nil {
			return fail(err)
		}
		if err = verifyProfileItem(v, in.Source); err != nil {
			return fail(err)
		}
		if v["path"] != row.Path || v["fruit_id"] != row.FruitID || v["blob_sha"] != row.Blob || v["sha256"] != row.SHA || v["content_returned"] != false || v["state"] != "PINNED_ARTIFACT_VERIFIED_NOT_ACTIVATED" {
			return fail(errors.New("PROFILE_AFFINITY_SOURCE_MISMATCH"))
		}
		// Only the independently reviewed relation is exposed. No external instruction body or
		// provider is loaded. A fresh authenticated consumer may resolve that immutable fruit.
		v["reviewed_affinity"] = row
		v["candidate_owner_not_authority_transfer"] = true
		v["agent_execution_observed"] = false
		return profileFederatedResult(m, v, in.ParentCorrelation)
	})
}
