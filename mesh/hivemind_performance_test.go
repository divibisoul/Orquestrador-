package mesh

import (
	"testing"
	"time"
)

func TestHivemindWindowSeparatesFailuresAndCapsSamples(t *testing.T) {
	p := &PeerClient{}
	for i := 1; i <= 40; i++ {
		p.observeAuthenticatedPerformance("N01", time.Duration(i)*time.Millisecond, true)
	}
	p.observeAuthenticatedPerformance("N01", time.Second, false)
	p.observeAuthenticatedPerformance("N01", 0, true)
	p.observeAuthenticatedPerformance("fake", time.Second, true)
	a := p.performanceSnapshot()
	o := a["N01"]
	if len(a) != 1 || len(o.samples) != 32 || o.samples[0] != int64(9*time.Millisecond) || o.authenticated != 41 || o.failed != 1 || o.excluded != 1 {
		t.Fatalf("wrong window: %+v", o)
	}
	o.samples[0] = 0
	if p.performanceSnapshot()["N01"].samples[0] == 0 {
		t.Fatal("snapshot aliases native source measurements")
	}
}
