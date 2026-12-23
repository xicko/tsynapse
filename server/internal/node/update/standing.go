package update

import (
	"context"
	"strings"
	"sync"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const longestReason = 300

type standing struct {
	mutex   sync.Mutex
	now     nodelink.Update
	changes chan struct{}
}

func newStanding(state nodelink.UpdateState, reason string) *standing {
	return &standing{now: nodelink.Update{State: state, Reason: reason}, changes: make(chan struct{}, 1)}
}

func (s *standing) Update() nodelink.Update {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.now
}

func (s *standing) Changes() <-chan struct{} {
	return s.changes
}

func (s *standing) say(state nodelink.UpdateState, reason string) (isNew bool) {
	next := nodelink.Update{State: state, Reason: short(reason)}
	s.mutex.Lock()
	isNew = s.now != next
	s.now = next
	s.mutex.Unlock()
	if isNew {
		ring(s.changes)
	}
	return isNew
}

func ring(bell chan struct{}) {
	select {
	case bell <- struct{}{}:
	default:
	}
}

func short(text string) string {
	plain := []rune(strings.TrimSpace(strings.Map(func(character rune) rune {
		if unicode.IsPrint(character) {
			return character
		}
		return ' '
	}, text)))
	if len(plain) > longestReason {
		return string(plain[:longestReason-1]) + "…"
	}
	return string(plain)
}

type Fixed struct {
	*standing
}

func Never(reason string) Fixed {
	return Fixed{newStanding(nodelink.UpdateImpossible, reason)}
}

func (Fixed) Linked(nodelink.HubRelease) {}
func (Fixed) Told(nodelink.HubRelease)   {}
func (Fixed) Unlinked()                  {}

func (Fixed) Care(ctx context.Context, _ func() string) (leaves bool) {
	<-ctx.Done()
	return false
}
