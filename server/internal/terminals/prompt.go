package terminals

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	quietPrompt   = 300 * time.Millisecond
	longestPrompt = 5 * time.Second
)

func (s *session) typeAtPrompt(text string) {
	look := time.NewTicker(quietPrompt)
	defer look.Stop()
	latest := time.After(longestPrompt)
	before := int64(0)
	for {
		select {
		case <-s.running.Done():
			return
		case <-latest:
			s.typeFirst(text)
			return
		case <-look.C:
		}
		printed, _ := s.position()
		if printed > 0 && printed == before {
			s.typeFirst(text)
			return
		}
		before = printed
	}
}

func (s *session) typeFirst(text string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.line == nil || s.wasTypedInto {
		return
	}
	s.typed = append(s.typed, text...)
	poke.Send(s.input)
}
