package terminals

import (
	"cmp"
	"context"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	endTmuxAction = "tmux.end"
	wouldResize   = "terminals:would-resize"

	tmuxTimeout      = nodelink.TmuxAnswersWithin + 3*time.Second
	mostTmuxSessions = 100
	longestTmuxName  = 200
	longestFolder    = 1000
)

var (
	tmuxSessionID = regexp.MustCompile(`^[0-9]{1,20}-[0-9]{1,20}-[0-9]{1,20}$`)
	tmuxWindowID  = regexp.MustCompile(`^[0-9]{1,20}$`)
)

func (s *Service) tmuxSessions(ctx context.Context, owner string) TmuxSessionList {
	ctx, cancel := context.WithTimeout(ctx, tmuxTimeout)
	defer cancel()
	nodes := s.dependencies.Nodes.WithCapability(toComputers.capability)
	answers, failures := make([][]TmuxSession, len(nodes)), make([]error, len(nodes))
	var asking sync.WaitGroup
	for place, nodeID := range nodes {
		asking.Go(func() { answers[place], failures[place] = s.askForTmux(ctx, owner, nodeID) })
	}
	asking.Wait()
	list := TmuxSessionList{Items: append([]TmuxSession{}, slices.Concat(answers...)...), Complete: true}
	for place, err := range failures {
		if err != nil {
			list.Complete = false
			list.SilentNodeIDs = append(list.SilentNodeIDs, nodes[place])
			s.dependencies.Logger.Info("a node does not name its tmux sessions", "node", nodes[place], "error", err)
		}
	}
	slices.SortStableFunc(list.Items, func(a, b TmuxSession) int {
		return cmp.Or(b.ActiveAt.Compare(a.ActiveAt), cmp.Compare(a.NodeID+a.ID, b.NodeID+b.ID))
	})
	return list
}

func (s *Service) askForTmux(ctx context.Context, owner, nodeID string) ([]TmuxSession, error) {
	var answer nodelink.TmuxList
	err := s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodTmuxList, struct{}{}, &answer)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var sessions []TmuxSession
	for _, told := range answer.Sessions[:min(len(answer.Sessions), mostTmuxSessions)] {
		if tmuxSessionID.MatchString(told.ID) {
			sessions = append(sessions, TmuxSession{
				ID:          told.ID,
				NodeID:      nodeID,
				Name:        visible(told.Name, longestTmuxName),
				CreatedAt:   told.CreatedAt.UTC(),
				ActiveAt:    told.ActiveAt.UTC(),
				Attached:    max(0, told.Attached),
				TerminalIDs: s.ownedAt(owner, nodeID, told.TerminalIDs),
				Windows:     tmuxWindowsOf(told),
			})
		}
	}
	return sessions, nil
}

func (s *Service) ownedAt(owner, nodeID string, terminalIDs []string) []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	owned := []string{}
	for _, id := range terminalIDs {
		if known := s.sessions[id]; known != nil && known.owner == owner && known.isAt(nodeID, toComputers) {
			owned = append(owned, id)
		}
	}
	return owned
}

func tmuxWindowsOf(session nodelink.TmuxSession) []TmuxWindow {
	windows := []TmuxWindow{}
	for _, told := range session.Windows {
		if !tmuxWindowID.MatchString(told.ID) {
			continue
		}
		window := TmuxWindow{ID: told.ID, Name: visible(told.Name, longestTmuxName), Active: told.IsActive, Agents: []TmuxAgent{}}
		for _, pane := range told.Panes {
			folder := visible(pane.Directory, longestFolder)
			if pane.IsActive {
				window.Running, window.Directory = programName(pane.Running), folder
			}
			if pane.Agent != "" {
				window.Agents = append(window.Agents, TmuxAgent{
					Name:      programName(pane.Agent),
					Title:     visible(pane.Title, longestTmuxName),
					Directory: folder,
				})
			}
		}
		windows = append(windows, window)
	}
	return windows
}

func visible(text string, longest int) string {
	return shorten.First(strings.Map(func(letter rune) rune {
		if !unicode.IsPrint(letter) {
			return -1
		}
		return letter
	}, text), longest)
}

func (s *Service) endTmux(ctx context.Context, nodeID, sessionID string) error {
	if !slices.Contains(s.dependencies.Nodes.WithCapability(toComputers.capability), nodeID) {
		s.record(ctx, endTmuxAction, nodeID, core.Refused)
		return errNoTerminals
	}
	asking, cancel := context.WithTimeout(ctx, tmuxTimeout)
	defer cancel()
	if err := s.dependencies.Nodes.Call(asking, nodeID, nodelink.MethodTmuxEnd, nodelink.TmuxEnd{SessionID: sessionID}, nil); err != nil {
		s.record(ctx, endTmuxAction, nodeID, core.Failed)
		return core.NodeError(err)
	}
	s.record(ctx, endTmuxAction, nodeID, core.Succeeded)
	return nil
}

func (s *Service) changeTmux(ctx context.Context, owner string, change nodelink.TmuxChange) (Terminal, error) {
	changing, err := s.find(ctx, owner, change.TerminalID)
	if err != nil {
		return Terminal{}, err
	}
	if changing.describe().Tmux == nil {
		return Terminal{}, huma.Error409Conflict("the terminal does not show a tmux session")
	}
	ctx, cancel := context.WithTimeout(ctx, tmuxTimeout)
	defer cancel()
	var view nodelink.TmuxView
	if err := s.dependencies.Nodes.Call(ctx, changing.terminal.NodeID, nodelink.MethodTmuxChange, change, &view); err != nil {
		return Terminal{}, core.NodeError(err)
	}
	changing.showTmux(view)
	return changing.describe(), nil
}

func (s *session) showTmux(view nodelink.TmuxView) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.tmux = tmuxOf(view)
}

func tmuxOf(view nodelink.TmuxView) *TerminalTmux {
	if !tmuxSessionID.MatchString(view.SessionID) {
		return nil
	}
	return &TerminalTmux{SessionID: view.SessionID, Name: visible(view.Name, longestTmuxName), Others: max(0, view.Others), Fits: view.Fits}
}

func (w wish) opening(keepAs string) (method string, parameters any) {
	request := w.request
	request.KeepAs = keepAs
	if w.tmux == nil {
		return w.way().open, request
	}
	return nodelink.MethodTmuxAttach, nodelink.TmuxAttach{
		TerminalOpen: request,
		SessionID:    w.tmux.SessionID,
		WindowID:     w.tmux.WindowID,
		Fits:         w.tmux.Fits,
	}
}

func explainResize(err error) error {
	if !nodelink.HasCode(err, nodelink.CodeWouldResize) {
		return nil
	}
	return core.Problem(http.StatusConflict, wouldResize, "Another screen has this session open, and the tmux there is older than 3.2. Opening it here gives the window the size of this screen, there too.")
}
