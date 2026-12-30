package orchestrator

import "testing"

func TestECCLineageIsOwnedByExistingOptionalArsenal(t *testing.T) {
	const operation = "agent.arsenal.ecc.lineage.verify@1.0.0"
	owners := 0
	for _, agent := range N07Agents() {
		for _, c := range agent.Capabilities {
			if c == operation {
				t.Fatal("optional ECC advertised as mandatory")
			}
		}
		for _, c := range agent.OptionalCapabilities {
			if c == operation {
				owners++
				if agent.ID != "n07.agent-arsenal" {
					t.Fatal("wrong ECC owner")
				}
			}
		}
	}
	if owners != 1 {
		t.Fatalf("expected existing singular Arsenal owner, got %d", owners)
	}
}
