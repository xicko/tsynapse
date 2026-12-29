package agent

func (s *session) halt(tool string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.ending == "" && !s.isHalting() && s.state == stateWorking {
		s.halted = tool
		s.haltTimer = s.after(s.timing.halt, s.closeHalted)
	}
}

func (s *session) closeHalted() {
	s.mutex.Lock()
	isStuck := s.ending == "" && s.isHalting()
	if isStuck {
		reason := "nobody answered"
		if s.stopping != nil {
			reason = stoppedTurn
		}
		s.logger.Warn("an agent did not end its turn, so its program ends", "session", s.id, "run", s.run, "reason", reason)
		s.enter(stateIdle)
		s.ending, s.reason = stateIdle, reason
	}
	s.mutex.Unlock()
	if isStuck {
		s.end(stateIdle, "")
	}
}
