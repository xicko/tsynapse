package agent

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	lastEvents     = 5 * time.Second
	lastEventsLook = 50 * time.Millisecond
)

func (e *Executor) allowed() []string {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return e.roots
}

func (e *Executor) wantedRoots() []string {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return e.wanted
}

func (e *Executor) want(roots []string) bool {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	isNew := !slices.Equal(e.wanted, roots)
	e.wanted = roots
	return isNew
}

func (e *Executor) use(wanted, roots []string) []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if !slices.Equal(e.wanted, wanted) {
		return nil
	}
	e.roots = roots
	var strayed []*session
	for _, running := range e.sessions {
		if !isAllowed(roots, running.directory) {
			strayed = append(strayed, running)
		}
	}
	return strayed
}

func (e *Executor) Adapt(settings config.Node) {
	if !e.want(settings.AgentRoots) {
		return
	}
	var roots []string
	for _, entry := range settings.AgentRoots {
		opened, err := openRoots([]string{entry})
		if err != nil {
			e.logger.Warn("agents cannot work in a folder", "error", err)
			continue
		}
		roots = append(roots, opened...)
	}
	e.shutDown(e.use(settings.AgentRoots, roots), folderReason)
}

func (e *Executor) TurnOff() {
	e.mutex.Lock()
	e.closed = true
	e.mutex.Unlock()
	e.shutDown(e.running(), turnedOffReason)
	for deadline := time.Now().Add(lastEvents); e.hasEvents() && time.Now().Before(deadline); {
		time.Sleep(lastEventsLook)
	}
}

func (e *Executor) hasEvents() bool {
	return slices.ContainsFunc(e.allBoxes(), func(box *outbox) bool { return !box.isEmpty() })
}
