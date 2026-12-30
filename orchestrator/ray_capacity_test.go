package orchestrator

import (
	"context"
	"github.com/divibisoul/Orquestrador-/protocol"
	"github.com/divibisoul/Orquestrador-/supergpu"
	"os"
	"path/filepath"
	"testing"
)

func TestRayCapacityRegistersOnlyVerifiedBridgeAndRejectsSnapshotOverride(t *testing.T) {
	e := newMeshGPUHarness(t)
	defer e.Shutdown(context.Background())
	r := supergpu.New(nil)
	r.Discover()
	root, _ := filepath.Abs("..")
	if _, err := os.Stat(filepath.Join(root, "integrations/external/ray/python/ray/autoscaler/_private/resource_demand_scheduler.py")); err != nil {
		t.Skip("pinned Ray source submodule not materialized")
	}
	a := supergpu.NewRayCapacity("/usr/bin/python3", filepath.Join(root, "integrations/ray-capacity/audit.py"), filepath.Join(root, "integrations/external/ray"))
	if err := RegisterRayCapacity(e, r, a); err != nil {
		t.Fatal(err)
	}
	call := func(raw string) error {
		m := protocol.NewMessage(protocol.N06, protocol.N07, "request", RayCapacityOperation, nil)
		m.Metadata["ray_capacity_json"] = raw
		_, err := e.Submit(context.Background(), m)
		return err
	}
	if err := call(`{"snapshot":{"cpu_parallelism":777,"accelerator_free":99},"demands":[{"kind":"CPU_PARALLELISM","units":1}]}`); err == nil {
		t.Fatal("caller supplied fake runtime capacity accepted")
	}
	if err := call(`{"demands":[{"kind":"CPU_PARALLELISM","units":1}]}`); err != nil {
		t.Fatal(err)
	}
}
