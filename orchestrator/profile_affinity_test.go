package orchestrator

import (
	"testing"
)

func TestReviewedProfileAffinityRegistry(t *testing.T) {
	entries, e := loadProfileAffinities()
	if e != nil {
		t.Fatal(e)
	}
	if len(entries) != 19 {
		t.Fatal(len(entries))
	}
	counts := map[string]int{}
	for id, v := range entries {
		counts[v.Owner]++
		if id != v.FruitID || v.ExecutionAuthorized || v.Dual.Transport != "SOUL_MESH" || !v.Dual.FreshAuthenticationRequired || v.Dual.Receives == "" || v.Dual.Returns == "" || v.Dual.Fruit == "" {
			t.Fatal(v)
		}
	}
	for _, owner := range []string{"N01", "N02", "N03", "N04", "N05", "N06", "N07", "SARA", "JEV"} {
		if counts[owner] < 2 {
			t.Fatal(owner, counts)
		}
	}
}
