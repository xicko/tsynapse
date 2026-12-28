package throttle

import (
	"testing"
	"testing/synctest"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (s *strays) state() (followed int, isLooking bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return len(s.trees), s.isLooking
}

func TestStraysAreLookedForOnlyWhileAnAgentIsThere(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		looked := newStrays(quiet(), func(string) bool { return false })
		one, two, late := &sliceSeat{}, &sliceSeat{}, &sliceSeat{}
		looked.follow(one, &processes.Tree{})
		looked.follow(two, &processes.Tree{})
		looked.forget(late)
		looked.follow(late, &processes.Tree{})
		if followed, isLooking := looked.state(); followed != 2 || !isLooking {
			t.Errorf("%d agents are followed, looking: %v", followed, isLooking)
		}
		looked.forget(one)
		looked.forget(two)
		until.StillAfter(laterStrays)
		if followed, isLooking := looked.state(); followed != 0 || isLooking {
			t.Errorf("%d agents are followed after all left, looking: %v", followed, isLooking)
		}
		next := &sliceSeat{}
		looked.follow(next, &processes.Tree{})
		if _, isLooking := looked.state(); !isLooking {
			t.Error("nothing looks for the strays of the next agent")
		}
		looked.forget(next)
		until.StillAfter(laterStrays)
	})
}
