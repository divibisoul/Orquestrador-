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
	"time"
)

const SwarmSourcePin = "ed38ba5329c20e48c03b4a4028f4a76a1a75e2d1"
const swarmSourceSHA = "a29080b40ad7597c25bf0930c46975ebb40b7a5a3f04d3f8266b221ca80685ed"
const swarmBridgeSHA = "917c558ac11776e1eaf4f9604abd973f9f3cb36d014ab0405c32551a3789f3c6"
const swarmFile = "src/lib/server/protocols/dag-scheduler.ts"

type SwarmStep struct {
	ID   string   `json:"id"`
	Deps []string `json:"dependsOnStepIds"`
}
type SwarmInput struct {
	Steps []SwarmStep       `json:"steps"`
	Entry *string           `json:"entryStepId"`
	State map[string]string `json:"stepState"`
}
type SwarmReceipt struct {
	Pin                 string            `json:"source_pin"`
	SHA                 string            `json:"source_sha256"`
	Engine              string            `json:"native_engine"`
	Scope               string            `json:"scope"`
	State               string            `json:"state"`
	DagMode             bool              `json:"dagMode"`
	Ready               []string          `json:"readyStepIds"`
	Completed           []string          `json:"completedStepIds"`
	Running             []string          `json:"runningStepIds"`
	Failed              []string          `json:"failedStepIds"`
	StepState           map[string]string `json:"stepState"`
	ExecutionAuthorized bool              `json:"executionAuthorized"`
	SchedulerChanged    bool              `json:"schedulerChanged"`
}
type SwarmReadiness struct {
	node, bridge, source string
	slots                chan struct{}
}

func NewSwarmReadiness(node, bridge, source string) *SwarmReadiness {
	return &SwarmReadiness{node, bridge, source, make(chan struct{}, 2)}
}
func NewSwarmReadinessFromEnv() *SwarmReadiness {
	return NewSwarmReadiness(os.Getenv("N07_SWARM_NODE"), os.Getenv("N07_SWARM_BRIDGE"), os.Getenv("N07_SWARM_SOURCE"))
}
func (a *SwarmReadiness) verified() ([]byte, error) {
	if a == nil || !filepath.IsAbs(a.node) || !filepath.IsAbs(a.bridge) || !filepath.IsAbs(a.source) {
		return nil, errors.New("SWARM_NOT_CONFIGURED")
	}
	if _, e := pinNativeBytes(filepath.Join(a.source, swarmFile), swarmSourceSHA, 65536, "SWARM_SOURCE_UNVERIFIED"); e != nil {
		return nil, e
	}
	return pinNativeBytes(a.bridge, swarmBridgeSHA, 65536, "SWARM_BRIDGE_UNVERIFIED")
}
func (a *SwarmReadiness) Configured() bool { _, e := a.verified(); return e == nil }

var swarmID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")

func validSwarmID(s string) bool {
	return swarmID.MatchString(s) && s != "__proto__" && s != "constructor" && s != "prototype"
}
func expectedSwarm(raw []byte) (SwarmReceipt, error) {
	fail := func() (SwarmReceipt, error) { return SwarmReceipt{}, errors.New("SWARM_INPUT_INVALID") }
	var in SwarmInput
	if len(raw) == 0 || len(raw) > 65536 || strictJSON(raw, &in) != nil || len(in.Steps) == 0 || len(in.Steps) > 128 || in.State == nil {
		return fail()
	}
	var keys map[string]json.RawMessage
	if json.Unmarshal(raw, &keys) != nil || len(keys) != 3 || keys["entryStepId"] == nil {
		return fail()
	}
	graph := map[string][]string{}
	dag := false
	for _, s := range in.Steps {
		if !validSwarmID(s.ID) || s.Deps == nil || len(s.Deps) > 64 {
			return fail()
		}
		if _, yes := graph[s.ID]; yes {
			return fail()
		}
		seen := map[string]bool{}
		for _, d := range s.Deps {
			if !validSwarmID(d) || seen[d] {
				return fail()
			}
			seen[d] = true
		}
		graph[s.ID] = s.Deps
		if len(s.Deps) > 0 {
			dag = true
		}
	}
	if in.Entry != nil {
		d, ok := graph[*in.Entry]
		if !ok || len(d) > 0 {
			return fail()
		}
	}
	visited := map[string]int{}
	var visit func(string) bool
	visit = func(id string) bool {
		d, ok := graph[id]
		if !ok || visited[id] == 1 {
			return false
		}
		if visited[id] == 2 {
			return true
		}
		visited[id] = 1
		for _, v := range d {
			if !visit(v) {
				return false
			}
		}
		visited[id] = 2
		return true
	}
	for id := range graph {
		if !visit(id) {
			return fail()
		}
	}
	for id, s := range in.State {
		d, ok := graph[id]
		if !ok {
			return fail()
		}
		switch s {
		case "pending", "failed":
		case "ready", "running", "completed":
			for _, v := range d {
				if in.State[v] != "completed" {
					return fail()
				}
			}
		default:
			return fail()
		}
	}
	r := SwarmReceipt{Pin: SwarmSourcePin, SHA: swarmSourceSHA, Engine: "SwarmClaw.computeStepReadiness", Scope: "CALLER_SUPPLIED_DAG_STATE_READINESS_ONLY", State: "LINEAR_CURSOR_REQUIRED", DagMode: dag, Ready: []string{}, Completed: []string{}, Running: []string{}, Failed: []string{}, StepState: map[string]string{}}
	if !dag {
		for k, v := range in.State {
			r.StepState[k] = v
		}
		return r, nil
	}
	r.State = "DAG_READINESS_OBSERVED"
	for _, s := range in.Steps {
		v := in.State[s.ID]
		if v == "" {
			v = "pending"
		}
		r.StepState[s.ID] = v
	}
	for changed := true; changed; {
		changed = false
		for _, s := range in.Steps {
			state := r.StepState[s.ID]
			if state == "failed" || state == "completed" || state == "running" {
				continue
			}
			for _, d := range s.Deps {
				if r.StepState[d] == "failed" {
					r.StepState[s.ID] = "failed"
					changed = true
					break
				}
			}
		}
	}
	for _, s := range in.Steps {
		if r.StepState[s.ID] == "pending" {
			ready := true
			for _, d := range s.Deps {
				if r.StepState[d] != "completed" {
					ready = false
					break
				}
			}
			if ready {
				r.StepState[s.ID] = "ready"
			}
		}
		switch r.StepState[s.ID] {
		case "ready":
			r.Ready = append(r.Ready, s.ID)
		case "completed":
			r.Completed = append(r.Completed, s.ID)
		case "running":
			r.Running = append(r.Running, s.ID)
		case "failed":
			r.Failed = append(r.Failed, s.ID)
		}
	}
	return r, nil
}
func (a *SwarmReadiness) Audit(ctx context.Context, raw json.RawMessage) (SwarmReceipt, error) {
	var result SwarmReceipt
	if ctx == nil {
		return result, errors.New("SWARM_CONTEXT_REQUIRED")
	}
	expected, e := expectedSwarm(raw)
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
		return result, errors.New("SWARM_BUSY")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, a.node, "--input-type=module", "-e", string(bridge), a.source)
	cmd.Env = []string{"PATH=/usr/bin:/bin", "LANG=C.UTF-8"}
	cmd.Stdin = bytes.NewReader(raw)
	out := &nativeBoundedOutput{limit: 32768}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	if cmd.Run() != nil {
		return result, errors.New("SWARM_NATIVE_UNCONFIRMED")
	}
	if strictJSON(out.b.Bytes(), &result) != nil || !reflect.DeepEqual(result, expected) {
		return SwarmReceipt{}, errors.New("SWARM_RECEIPT_INVALID")
	}
	return result, nil
}
