package terminals

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const wholeWindow = 256 << 10

type screen struct {
	*testing.T
	allowance

	unreported int
}

func onScreen(t *testing.T, test func(s *screen)) {
	t.Helper()
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		test(&screen{T: t, allowance: newAllowance(wholeWindow)})
	})
}

func (s *screen) fill() {
	for left := s.left(outputSize); left > 0; left = s.left(outputSize) {
		s.spend(left)
	}
}

func (s *screen) show(count int) {
	s.Helper()
	s.unreported += count
	if s.unreported < reportedLate {
		return
	}
	if !s.restore(s.unreported) {
		s.Fatalf("%d bytes were not waiting", s.unreported)
	}
	s.unreported = 0
}

func (s *screen) flood(lasts time.Duration, perSecond int) {
	s.Helper()
	const part = 2 << 10
	for began := time.Now(); time.Since(began) < lasts; {
		s.fill()
		until.StillAfter(part * time.Second / time.Duration(perSecond))
		s.show(part)
	}
}

func (s *screen) want(least, most int) {
	s.Helper()
	if s.ahead < least || s.ahead > most {
		s.Fatalf("%d bytes may wait for the screen, want %d to %d", s.ahead, least, most)
	}
}

func TestOnlyWhatASecondShowsWaitsForTheScreen(t *testing.T) {
	onScreen(t, func(s *screen) {
		s.flood(5*time.Second, 2<<20)
		s.want(wholeWindow, wholeWindow)
		s.flood(10*time.Second, 100<<10)
		s.want(80<<10, 130<<10)
		s.flood(30*time.Second, 10<<10)
		s.want(leastAhead, leastAhead)
		s.flood(5*time.Second, 2<<20)
		s.want(wholeWindow, wholeWindow)
	})
}

func TestASlowScreenNeverHasTheWholeWindowBeforeIt(t *testing.T) {
	onScreen(t, func(s *screen) {
		for range 20 {
			s.flood(500*time.Millisecond, 50<<10)
			s.want(leastAhead, leastAhead)
		}
	})
}

func TestADistantScreenGetsTheWholeWindow(t *testing.T) {
	onScreen(t, func(s *screen) {
		for range 5 {
			s.fill()
			until.StillAfter(400 * time.Millisecond)
			for s.outstanding > 0 {
				s.show(min(16<<10, s.outstanding))
			}
		}
		s.want(wholeWindow, wholeWindow)
	})
}

func TestAPauseSaysNothingAboutTheLine(t *testing.T) {
	onScreen(t, func(s *screen) {
		s.flood(5*time.Second, 2<<20)
		s.show(s.outstanding - s.unreported)
		for range 1000 {
			s.spend(s.left(1000))
			until.StillAfter(10 * time.Millisecond)
			s.show(1000)
			until.StillAfter(time.Minute)
		}
		s.want(wholeWindow, wholeWindow)
	})
}
