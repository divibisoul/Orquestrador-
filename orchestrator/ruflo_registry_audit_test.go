package orchestrator

import (
	"reflect"
	"testing"
)

func TestRufloProjectionPreservesDescriptorAndRegistration(t *testing.T) {
	d, err := rufloProjection("n07.agent-arsenal", []string{LocalCrewReceiptAuditOperation, RufloRegistryAuditOperation, "not-owned@1.0.0"}, "N06", "correlation")
	if err != nil {
		t.Fatal(err)
	}
	if d.AgentID != "n07.agent-arsenal" || d.Role != "bounded-external-agent-fabric" || !reflect.DeepEqual(d.RegisteredCapabilities, []string{LocalCrewReceiptAuditOperation, RufloRegistryAuditOperation}) {
		t.Fatal(d)
	}
	if _, err = rufloProjection("agent-1", nil, "N06", "correlation"); err == nil {
		t.Fatal("upstream default impersonates SOUL owner")
	}
	if _, err = rufloProjection("n07.agent-arsenal", nil, "N07", "correlation"); err == nil {
		t.Fatal("invalid peer")
	}
}

func TestRufloProjectionMatchesActualVersionAlias(t *testing.T) {
	d, err := rufloProjection("n07.executor", []string{"mesh.supergpu.execute@1.0.0", "mesh.supergpu.execute@1.1.0", "mesh.supergpu.parallel@1.0.0", "local-execution-other@1.0.0"}, "N06", "alias")
	if err != nil || !reflect.DeepEqual(d.RegisteredCapabilities, []string{"mesh.supergpu.execute@1.1.0", "mesh.supergpu.parallel@1.0.0"}) {
		t.Fatal(d, err)
	}
}
