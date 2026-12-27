package agent

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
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

func (e *Executor) absent() []string {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	return e.missing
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

func (e *Executor) use(wanted, roots, missing []string) []*session {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	if !slices.Equal(e.wanted, wanted) {
		return nil
	}
	if len(missing) > 0 && !slices.Equal(e.missing, missing) {
		e.logger.Warn("agents cannot work in folders that are missing", "folders", len(missing))
	}
	e.roots, e.missing = roots, missing
	var strayed []*session
	for _, running := range e.sessions {
		if !e.isWorkplace(roots, running.directory) {
			strayed = append(strayed, running)
		}
	}
	return strayed
}

func (e *Executor) Adapt(settings config.Node) {
	if !e.want(settings.AgentRoots) {
		return
	}
	strayed, _ := e.openFolders()
	e.shutDown(strayed, folderReason)
}

func (e *Executor) openFolders() ([]*session, error) {
	wanted := e.wantedRoots()
	roots, missing, err := openRoots(wanted)
	return e.use(wanted, roots, missing), err
}

func (e *Executor) TurnOff() {
	e.mutex.Lock()
	e.closed = true
	e.mutex.Unlock()
	e.shutDown(e.running(), turnedOffReason)
	for deadline := time.Now().Add(lastEvents); e.hasEvents() && clock.AwakeUntil(deadline) > 0; {
		time.Sleep(lastEventsLook)
	}
}

func (e *Executor) hasEvents() bool {
	return slices.ContainsFunc(e.allBoxes(), func(box *outbox) bool { return !box.isEmpty() })
}
