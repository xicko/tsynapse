package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostTmuxSessions = 100
	mostTmuxWindows  = 100
	mostTmuxPanes    = 50
	tmuxPatience     = nodelink.TmuxAnswersWithin - tmux.ClosesWithin
	arrivalPause     = 50 * time.Millisecond
)

var (
	errTmuxGone       = nodelink.Errorf(nodelink.CodeNotFound, "the tmux session is gone")
	errTmuxWindowGone = nodelink.Errorf(nodelink.CodeNotFound, "the tmux window is gone")
	errWouldResize    = nodelink.Errorf(nodelink.CodeWouldResize, "this version of tmux would shrink the window for whoever has it open")
	errTmuxSilent     = nodelink.Errorf(nodelink.CodeUnavailable, "tmux on this computer does not answer, try again in a moment")
	errNotTmux        = nodelink.Errorf(nodelink.CodeInvalid, "this terminal does not show a tmux session")

	errNotAttached = fmt.Errorf("%w: its terminal is not attached", tmux.ErrGone)
)

type attachment struct {
	changing sync.Mutex
	isChosen bool
	lookedAt time.Time
	watched  bool

	view nodelink.TmuxView
}

func (e *Executor) listTmux(ctx context.Context, hub node.Caller) (nodelink.TmuxList, error) {
	ctx, cancel := context.WithTimeout(ctx, tmuxPatience)
	defer cancel()
	answer := nodelink.TmuxList{Sessions: []nodelink.TmuxSession{}}
	sessions, err := e.tmux.List(ctx)
	if errors.Is(err, tmux.ErrNotRunning) {
		return answer, nil
	}
	if err != nil {
		return answer, e.explainTmux(err)
	}
	own := e.of(hub)
	for _, known := range sessions[:min(len(sessions), mostTmuxSessions)] {
		listed := nodelink.TmuxSession{
			ID:        known.ID,
			Name:      known.Name,
			CreatedAt: known.CreatedAt,
			ActiveAt:  known.ActiveAt,
			Attached:  e.othersAt(known),
			Windows:   windowsOf(known),
		}
		for _, terminal := range own {
			if terminal.showsClientOf(known) {
				listed.TerminalIDs = append(listed.TerminalIDs, terminal.id)
			}
		}
		answer.Sessions = append(answer.Sessions, listed)
	}
	return answer, nil
}

func windowsOf(session tmux.Session) []nodelink.TmuxWindow {
	windows := []nodelink.TmuxWindow{}
	for _, window := range session.Windows[:min(len(session.Windows), mostTmuxWindows)] {
		listed := nodelink.TmuxWindow{ID: window.ID, Name: window.Name, IsActive: window.IsActive, Panes: []nodelink.TmuxPane{}}
		for _, pane := range window.Panes[:min(len(window.Panes), mostTmuxPanes)] {
			listed.Panes = append(listed.Panes, nodelink.TmuxPane{
				IsActive:  pane.IsActive,
				Running:   pane.Running,
				Directory: pane.Directory,
				Agent:     pane.Agent,
				Title:     pane.Title,
			})
		}
		windows = append(windows, listed)
	}
	return windows
}

func (s *session) showsClientOf(shown tmux.Session) bool {
	for _, client := range shown.Clients {
		if s.console.holds(client.Process) {
			return true
		}
	}
	return false
}

func (e *Executor) othersAt(shown tmux.Session) int {
	e.mutex.Lock()
	defer e.mutex.Unlock()
	others := 0
	for _, client := range shown.Clients {
		if !e.shows(client) {
			others++
		}
	}
	return others
}

func (e *Executor) shows(client tmux.Client) bool {
	for _, kept := range e.kept {
		if kept.console.holds(client.Process) {
			return true
		}
	}
	return false
}

func (e *Executor) attachTmux(ctx context.Context, hub node.Caller, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.TmuxAttach
	if err := json.Unmarshal(body, &request); err != nil || request.KeepAs == "" {
		return nil, errNotValid
	}
	if err := check(request.TerminalOpen); err != nil {
		return nil, err
	}
	asking, cancel := context.WithTimeout(ctx, tmuxPatience)
	defer cancel()
	shown, err := e.tmux.Find(asking, request.SessionID)
	if err != nil {
		return nil, e.explainTmux(err)
	}
	if request.WindowID != "" && !shown.HasWindow(request.WindowID) {
		return nil, errTmuxWindowGone
	}
	others := e.othersAt(shown)
	sparesSize := others > 0 && !request.Fits
	if sparesSize && !shown.CanSpareSize() {
		return nil, errWouldResize
	}
	plan, err := e.prepareTmux(asking, shown, request.WindowID, sparesSize)
	if err != nil {
		return nil, err
	}
	return e.begin(ctx, hub, request.TerminalOpen, plan, &attachment{
		isChosen: request.Fits,
		lookedAt: clock.Now(),
		view:     nodelink.TmuxView{SessionID: shown.ID, Name: shown.Name, Others: others, Fits: !sparesSize},
	}, stream)
}

func (e *Executor) prepareTmux(ctx context.Context, shown tmux.Session, windowID string, sparesSize bool) (launch, error) {
	account, err := user.Current()
	if err != nil {
		return launch{}, fmt.Errorf("find the account of this node: %w", err)
	}
	directory, err := findDirectory(account.HomeDir, "")
	if err != nil {
		return launch{}, err
	}
	program, arguments, err := e.tmux.Attach(ctx, shown, windowID, sparesSize)
	if err != nil {
		return launch{}, e.explainTmux(err)
	}
	return launch{
		path:        program,
		arguments:   arguments,
		directory:   directory,
		environment: forScreens(tmux.Environment(os.Environ())),
	}, nil
}

func (e *Executor) explainTmux(err error) error {
	if errors.Is(err, tmux.ErrGone) || errors.Is(err, tmux.ErrNotRunning) {
		return errTmuxGone
	}
	e.logger.Warn("tmux does not answer", "error", err)
	return errTmuxSilent
}

func (e *Executor) endTmux(ctx context.Context, body json.RawMessage) error {
	var request nodelink.TmuxEnd
	if err := json.Unmarshal(body, &request); err != nil {
		return errNotValid
	}
	ctx, cancel := context.WithTimeout(ctx, tmuxPatience)
	defer cancel()
	if err := e.tmux.End(ctx, request.SessionID); err != nil {
		return e.explainTmux(err)
	}
	return nil
}

func (e *Executor) changeTmux(ctx context.Context, hub node.Caller, body json.RawMessage) (any, error) {
	var request nodelink.TmuxChange
	if err := json.Unmarshal(body, &request); err != nil {
		return nil, errNotValid
	}
	found := e.find(hub, request.TerminalID)
	if found == nil {
		return nil, errNotOpen
	}
	if found.shows == nil {
		return nil, errNotTmux
	}
	ctx, cancel := context.WithTimeout(ctx, tmuxPatience)
	defer cancel()
	found.shows.changing.Lock()
	defer found.shows.changing.Unlock()
	if request.WindowID != "" {
		if err := e.showWindow(ctx, found.tmuxView().SessionID, request.WindowID); err != nil {
			return nil, err
		}
	}
	if request.Fits != nil {
		found.shows.isChosen = *request.Fits
	}
	if err := e.adjustOnceAttached(ctx, found); err != nil {
		return nil, e.explainTmux(err)
	}
	return found.tmuxView(), nil
}

func (e *Executor) adjustOnceAttached(ctx context.Context, kept *session) error {
	for {
		err := e.adjustTmux(ctx, kept, true)
		if !errors.Is(err, errNotAttached) {
			return err
		}
		select {
		case <-time.After(arrivalPause):
		case <-kept.alive.Done():
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (e *Executor) showWindow(ctx context.Context, sessionID, windowID string) error {
	shown, err := e.tmux.Find(ctx, sessionID)
	if err != nil {
		return e.explainTmux(err)
	}
	if !shown.HasWindow(windowID) {
		return errTmuxWindowGone
	}
	if err := e.tmux.Show(ctx, shown, windowID); err != nil {
		return e.explainTmux(err)
	}
	return nil
}

func (e *Executor) followTmux(kept *session) {
	if kept.shows == nil || kept.alive.Err() != nil {
		return
	}
	watched := kept.isWatched()
	kept.shows.changing.Lock()
	defer kept.shows.changing.Unlock()
	now := clock.Now()
	if watched == kept.shows.watched && (!watched || now.Sub(kept.shows.lookedAt) < e.limits.tmux) {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), tmuxPatience)
	defer cancel()
	if err := e.adjustTmux(ctx, kept, watched); err != nil {
		e.logger.Debug("look after the size of a tmux session", "terminal", kept.id, "error", err)
	}
	kept.shows.lookedAt = now
}

func (e *Executor) adjustTmux(ctx context.Context, kept *session, watched bool) error {
	sessions, err := e.tmux.List(ctx)
	if err != nil {
		return fmt.Errorf("look for the tmux session of a terminal: %w", err)
	}
	shown, client, isAttached := clientOf(sessions, kept.console.leader())
	if !isAttached {
		return errNotAttached
	}
	others := e.othersAt(shown)
	takesSize := others == 0 || kept.shows.isChosen && watched || !shown.CanSpareSize()
	if err := e.tmux.SpareSize(ctx, client, !takesSize); err != nil {
		return fmt.Errorf("adjust the size of a tmux session: %w", err)
	}
	kept.shows.watched = watched
	kept.showTmux(nodelink.TmuxView{SessionID: shown.ID, Name: shown.Name, Others: others, Fits: takesSize})
	return nil
}

func clientOf(sessions []tmux.Session, process int) (tmux.Session, tmux.Client, bool) {
	for _, shown := range sessions {
		for _, client := range shown.Clients {
			if client.Process == process {
				return shown, client, true
			}
		}
	}
	return tmux.Session{}, tmux.Client{}, false
}

func (s *session) isWatched() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.watched
}

func (s *session) tmuxView() nodelink.TmuxView {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.shows.view
}

func (s *session) showTmux(view nodelink.TmuxView) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.shows.view != view {
		s.shows.view = view
		s.tell()
	}
}
