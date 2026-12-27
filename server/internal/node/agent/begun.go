package agent

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const begunLimit = 1000

func (e *Executor) reserve(ctx context.Context, request nodelink.AgentStart, directory string) (*session, error) {
	for {
		e.mutex.Lock()
		existing := e.sessions[request.SessionID]
		if existing == nil {
			opened, err := e.register(request, directory)
			e.mutex.Unlock()
			return opened, err
		}
		e.mutex.Unlock()
		if existing.run == request.Run {
			return nil, nil
		}
		if existing.run > request.Run {
			return nil, nodelink.Errorf(nodelink.CodeForbidden, "a later run of this session already started")
		}
		go existing.end(stateStopped, "")
		select {
		case <-existing.done:
			e.release(existing)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (e *Executor) register(request nodelink.AgentStart, directory string) (*session, error) {
	if e.closed {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "tsynapse on this computer is stopping")
	}
	if !e.isWorkplace(e.roots, directory) {
		return nil, nodelink.Errorf(nodelink.CodeForbidden, folderReason)
	}
	if len(e.sessions) >= sessionLimit {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%d agents already run on this computer, stop one first", sessionLimit)
	}
	if e.hasBegun(request) {
		return nil, errUntold
	}
	box := e.boxes[request.SessionID]
	if box == nil {
		opened, err := openOutbox(e.state, request.SessionID, e.tell, e.logger)
		if err != nil {
			return nil, err
		}
		box = opened
		e.boxes[request.SessionID] = box
	}
	box.startAfter(request.LastEvent)
	opened := newSession(request.SessionID, request.Run, box, e.hub, e.timing.with(request.AnswerSeconds), e.logger)
	opened.directory, opened.tracker, opened.carry = directory, e.tracker, e.carry
	opened.answerSeconds = request.AnswerSeconds
	opened.queueProgram = e.queueProgram
	opened.upload, opened.pageShelves, opened.filesNamed = e.upload, e.pageShelves, e.filesNamed
	board, leave := e.live.join(request.SessionID)
	opened.live = board
	opened.sites = e.sites
	go func() {
		<-opened.done
		leave()
		e.sites.CloseSession(request.SessionID)
	}()
	e.sessions[request.SessionID] = opened
	e.rememberBegun(request)
	return opened, nil
}

func (e *Executor) hasBegun(request nodelink.AgentStart) bool {
	if slices.ContainsFunc(e.begun, func(run nodelink.AgentRun) bool {
		return run.SessionID == request.SessionID && run.Run >= request.Run
	}) {
		return true
	}
	box := e.boxes[request.SessionID]
	return request.Run == 1 && request.ResumeToken == "" && box != nil && !box.isEmpty()
}

func (e *Executor) rememberBegun(request nodelink.AgentStart) {
	e.begun = append(e.begun[max(0, len(e.begun)-begunLimit+1):], nodelink.AgentRun{SessionID: request.SessionID, Run: request.Run})
}
