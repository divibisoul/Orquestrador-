package supergpu

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestRayCapacityReadOnlyOnActualRuntime(t *testing.T) {
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	bridge := filepath.Join(root, "integrations/ray-capacity/audit.py")
	source := filepath.Join(root, "integrations/external/ray")
	if _, err = os.Stat(source); err != nil {
		t.Skip("pinned Ray source submodule not materialized")
	}
	native := NewRayCapacity("/usr/bin/python3", bridge, source)
	r := New(nil)
	r.Discover()
	before := r.Health()["reservations"]
	observation, err := native.Audit(context.Background(), r, []RayDemand{{"CPU_PARALLELISM", 1}, {"ACCELERATOR_LEASE", 1}})
	if err != nil {
		t.Fatal(err)
	}
	if observation.Snapshot.CPUParallelism != runtime.GOMAXPROCS(0) || observation.ResourceAllocated || observation.SchedulerPolicyChanged {
		t.Fatalf("incorrect observation: %+v", observation)
	}
	if r.Health()["reservations"] != before {
		t.Fatal("audit mutated runtime leases")
	}
	if _, err = native.Audit(context.Background(), r, []RayDemand{{"ACCELERATOR_LEASE", 2}}); err == nil {
		t.Fatal("invalid accelerator demand accepted")
	}
}

func TestRayMissingSourceCannotAdvertiseConfigured(t *testing.T) {
	root, _ := filepath.Abs("..")
	a := NewRayCapacity("/usr/bin/python3", filepath.Join(root, "integrations/ray-capacity/audit.py"), t.TempDir())
	if a.Configured() {
		t.Fatal("bridge alone advertised native Ray without pinned source")
	}
}
