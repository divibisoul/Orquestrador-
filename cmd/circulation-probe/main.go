// Opt-in local engineering proof for the N07 source. No external model or service.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/divibisoul/Orquestrador-/circulation"
	"github.com/divibisoul/Orquestrador-/jev"
	"github.com/divibisoul/Orquestrador-/mesh"
	"github.com/divibisoul/Orquestrador-/protocol"
	"log"
	"math"
	"os"
	"strings"
	"time"
)

var targets = []string{"N01", "N02", "N03", "N04", "N05", "N06", "SARA", "CCRO", "JEV"}

func hash(b []byte) string        { d := sha256.Sum256(b); return hex.EncodeToString(d[:]) }
func object(v any) map[string]any { r, _ := v.(map[string]any); return r }
func must(ok bool, msg string) {
	if !ok {
		log.Fatal(msg)
	}
}
func main() {
	if os.Getenv("SOUL_N01_CIRCULATION_ENABLED") != "true" || os.Getenv("N07_CIRCULATION_PROOF_OUTPUT") == "" {
		log.Fatal("CIRCULATION_PROBE_DISABLED")
	}
	client, e := mesh.NewPeerClient(nil)
	if e != nil {
		log.Fatal(e)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Minute)
	defer cancel()
	rows := []map[string]any{}
	save := func(target, mechanism string, r map[string]any) {
		r["origin"] = "N07"
		r["target"] = target
		r["mechanism"] = mechanism
		rows = append(rows, r)
		b, _ := json.MarshalIndent(rows, "", "  ")
		if e := os.WriteFile(os.Getenv("N07_CIRCULATION_PROOF_OUTPUT"), b, 0600); e != nil {
			log.Fatal(e)
		}
		fmt.Println(target, mechanism, r["state"])
	}
	request := func(ctx context.Context, target, cap, corr string, p map[string]any) (map[string]any, error) {
		r, e := client.CallWithCorrelation(ctx, target, cap, p, corr)
		if e != nil {
			if r != nil {
				return nil, fmt.Errorf("SOUL_MESH_REMOTE_ERROR:%s:%w", target, e)
			}
			return nil, e
		}
		v := object(r["payload"])
		if v == nil {
			return nil, errors.New("MESH_RESPONSE_PAYLOAD_INVALID")
		}
		return v, nil
	}
	sara := func(cap, corr string, p map[string]any) (map[string]any, error) {
		r, e := request(ctx, "N01", cap, corr, p)
		if e != nil {
			return nil, e
		}
		if r["owner"] != "SARA" || r["gateway"] != "N01" || r["correlationId"] != corr || r["upstreamCorrelationVerified"] != true {
			return nil, errors.New("SARA_MESH_RECEIPT_INVALID")
		}
		return object(r["payload"]), nil
	}
	source := circulation.NewSource(func(ctx context.Context, cap string, p map[string]any) (map[string]any, error) {
		target := p["target"].(string)
		corr, _ := p["correlationId"].(string)
		if cap == circulation.Control {
			corr = p["causationId"].(string)
		}
		key := os.Getenv("SOUL_CIRCULATION_N07_" + target + "_KEY")
		packet, e := circulation.SignOrigin("N07", target, cap, corr, p, key)
		if e != nil {
			return nil, e
		}
		var raw map[string]any
		switch target {
		case "SARA", "CCRO":
			raw, e = request(ctx, "N01", "sara.origin.circulation@1.0.0", corr, map[string]any{"capability": cap, "packet": packet})
		case "JEV":
			var status int
			raw, status, e = circulation.ForwardJEVOrigin(ctx, os.Getenv("N07_JEV_CIRCULATION_URL"), "N07", cap, corr, time.Now().UnixMilli(), packet)
			if e != nil && status >= 400 && status < 500 {
				return nil, fmt.Errorf("SOUL_MESH_REMOTE_ERROR:JEV:%d:%w", status, e)
			}
		default:
			raw, e = request(ctx, target, cap, corr, packet)
		}
		if e != nil {
			return nil, e
		}
		r, e := circulation.VerifyOwnerReceipt("N07", target, cap, corr, raw, key)
		if e != nil {
			return nil, e
		}
		if target == "JEV" || target == "SARA" || target == "CCRO" {
			b, _ := base64.StdEncoding.DecodeString(packet["body_b64"].(string))
			if r["bodySha256"] != hash(b) {
				return nil, errors.New("OWNER_RECEIPT_BODY_HASH_INVALID")
			}
		}
		if target == "JEV" && r["provider_executed"] != false {
			return nil, errors.New("JEV_PROVIDER_NOT_DISABLED")
		}
		if cap == circulation.Event {
			if r["state"] != "CONSUMED" || r["eventId"] != p["eventId"] {
				return nil, errors.New("OWNER_CONSUMPTION_INVALID")
			}
			if target == "CCRO" && r["ccro_validation"] != true {
				return nil, errors.New("CCRO_VALIDATION_INVALID")
			}
			if target != "JEV" && target != "SARA" && target != "CCRO" {
				b, _ := json.Marshal(p["data"])
				if r["dataSha256"] != hash(b) {
					return nil, errors.New("OWNER_DATA_HASH_INVALID")
				}
			}
		} else {
			if r["commandId"] != p["commandId"] || r["after"] != math.Max(1, math.Floor(8*p["processingRateFactor"].(float64))) || (r["state"] != "APPLIED" && r["state"] != "NO_EFFECT") {
				return nil, errors.New("OWNER_CONTROL_INVALID")
			}
		}
		return map[string]any{"state": r["state"], "evidence": r}, nil
	})
	defer source.Close()
	for _, target := range targets {
		corr := protocol.NewTraceID()
		var p map[string]any
		state := "AUTHENTICATED_TRANSPORT_RECEIVED"
		switch target {
		case "SARA":
			p, e = sara("sara.audit@1.0.0", corr, map[string]any{"input": "autonomia transparência consentimento integridade"})
			state = "BOUNDED_NATIVE_OPERATION_VERIFIED"
			must(e == nil && p["operation"] == "audit", fmt.Sprint("SARA audit ", e))
		case "CCRO":
			p, e = sara("sara.ccro.validate@1.0.0", corr, map[string]any{})
			state = "BOUNDED_NATIVE_OPERATION_VERIFIED"
			must(e == nil && object(p["result"])["valid"] == true, fmt.Sprint("CCRO validate ", e))
		case "JEV":
			// The owning structural validation is local to this N07 gateway, not a fictitious N07-to-self wire connection.
			pair := []byte(`{"request":{"state":{"fixture":"N07 local contract"},"model":"fixture","questions":{"route":{"type":"choice","instructions":"route","criteria":{"one":"first","two":null}}}},"response":{"model":"fixture","answers":{"route":{"type":"choice","choice":"one","probabilities":{"one":0.9,"two":0.1}}}}}`)
			j, err := jev.NewLocalEvidenceFromEnv().Validate(ctx, pair)
			must(err == nil && j["valid"] == true && j["provider_executed"] == false, fmt.Sprint("JEV local owner ", err))
			b, _ := json.Marshal(j)
			p = map[string]any{"metadata": map[string]any{"jev_evidence_json": string(b), "native_owner": "JEV", "gateway": "N07"}, "scope": "N07_LOCAL_MEDIATED_NATIVE_JEV_OPERATION"}
			state = "BOUNDED_NATIVE_OPERATION_VERIFIED"
		default:
			p, e = request(ctx, target, "mesh.ping", corr, map[string]any{"source": "N07", "purpose": "v3-native"})
			must(e == nil && p["ok"] == true && (p["nucleus"] == target || target == "N03" && p["handler"] == "N03.mesh.ping"), fmt.Sprint("mesh ", target, " ", e))
		}
		save(target, "MESH", map[string]any{"state": state, "correlationId": corr, "evidence": p})
		event, e := source.Publish(ctx, target, map[string]any{"origin": "N07", "fixture": true, "value": 17})
		must(e == nil && event["state"] == "CONSUMED", fmt.Sprint("event ", target, " ", e))
		save(target, "EVENT_BUS", event)
		c, e := source.Regulate(ctx, target, .5, .85)
		must(e == nil && c["state"] == "APPLIED" && object(c["evidence"])["before"] == float64(8), fmt.Sprint("control ", target, " ", e))
		ids := []string{}
		for i := 0; i < 4; i++ {
			o, e := source.Publish(ctx, target, map[string]any{"index": i})
			must(e == nil && o["state"] == "CONSUMED", fmt.Sprint("admission ", target, " ", e))
			ids = append(ids, o["eventId"].(string))
		}
		_, e = source.Publish(ctx, target, map[string]any{"index": 4})
		must(e != nil && len(e.Error()) > 0 && containsRemote(e), fmt.Sprint("refusal ", target, " ", e))
		refused := map[string]any{"state": "FAILED", "detail": e.Error()}
		repeat, e := source.Regulate(ctx, target, .5, .85)
		must(e == nil && repeat["state"] == "NO_EFFECT", fmt.Sprint("repeat ", target, " ", e))
		_, e = source.Publish(ctx, target, map[string]any{"index": 5})
		must(e != nil && containsRemote(e), fmt.Sprint("repeat refusal ", target, " ", e))
		c["admitted"] = ids
		c["refused"] = refused
		c["repeat"] = repeat
		c["again"] = map[string]any{"state": "FAILED", "detail": e.Error()}
		save(target, "VAGUS", c)
	}
}
func containsRemote(e error) bool { return strings.HasPrefix(e.Error(), "SOUL_MESH_REMOTE_ERROR:") }
