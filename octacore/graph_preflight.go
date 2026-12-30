package octacore

import (
	"errors"
	"fmt"
	"strings"
)

// A terminal frontier must cover the entire batch before admission. This is
// the same barrier relation as barrierReady (a job excludes itself), not a
// second scheduler and not a declaration that the jobs will succeed.
// FPLR: identity -> complete relation -> acyclicity -> reject before effect.
func validateBatchGraph(jobs []Job) error {
	type group struct {
		remaining int
		memberXOR int // one-based indexes; when remaining == 1, identifies the last producer.
		waiters   []int
	}
	groups := make(map[string]*group)
	identities := make(map[string]struct{}, len(jobs))
	memberships := make([]string, len(jobs))
	barriers := make([]string, len(jobs))
	for i, j := range jobs {
		if strings.TrimSpace(j.JobID) == "" {
			return fmt.Errorf("job %d has no identity", i)
		}
		if _, ok := identities[j.JobID]; ok {
			return errors.New("duplicate job identity")
		}
		identities[j.JobID] = struct{}{}
		if j.ParallelGroup != nil {
			name := strings.TrimSpace(*j.ParallelGroup)
			memberships[i] = name
			if name != "" {
				g := groups[name]
				if g == nil {
					g = &group{}
					groups[name] = g
				}
				g.remaining++
				g.memberXOR ^= i + 1
			}
		}
		if j.Barrier != nil {
			barriers[i] = strings.TrimSpace(*j.Barrier)
		}
	}
	queue := make([]int, 0, len(jobs))
	enqueued := make([]bool, len(jobs))
	enqueue := func(i int) {
		if !enqueued[i] {
			enqueued[i] = true
			queue = append(queue, i)
		}
	}
	for i, name := range barriers {
		if name == "" {
			enqueue(i)
			continue
		}
		g := groups[name]
		if g == nil || (g.remaining == 1 && memberships[i] == name) {
			return fmt.Errorf("job %d barrier has no external producer", i)
		}
		g.waiters = append(g.waiters, i)
	}
	for head := 0; head < len(queue); head++ {
		i := queue[head]
		name := memberships[i]
		if name == "" {
			continue
		}
		g := groups[name]
		g.remaining--
		g.memberXOR ^= i + 1
		switch g.remaining {
		case 0:
			for _, w := range g.waiters {
				enqueue(w)
			}
		case 1:
			// The sole producer may proceed once every other producer is terminal,
			// exactly matching barrierReady's exclusion of the current job.
			sole := g.memberXOR - 1
			if barriers[sole] == name {
				enqueue(sole)
			}
		}
	}
	if len(queue) != len(jobs) {
		return errors.New("batch dependency cycle: no complete executable frontier")
	}
	return nil
}
