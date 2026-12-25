package terminals

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type TmuxSession struct {
	ID          string       `json:"id" doc:"Names the session on its computer until it ends"`
	NodeID      string       `json:"nodeId"`
	Name        string       `json:"name"`
	CreatedAt   time.Time    `json:"createdAt"`
	ActiveAt    time.Time    `json:"activeAt" doc:"When it last printed something or somebody typed into it"`
	Attached    int          `json:"attached" minimum:"0" doc:"How many screens have it open, without the terminals of tsynapse"`
	TerminalIDs []string     `json:"terminalIds" nullable:"false" doc:"The open terminals of the caller that show it"`
	Windows     []TmuxWindow `json:"windows" nullable:"false"`
}

type TmuxWindow struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Active    bool        `json:"active,omitempty" doc:"The window that the session shows"`
	Running   string      `json:"running,omitempty" doc:"The program in its active pane"`
	Directory string      `json:"directory,omitempty" doc:"The folder of its active pane"`
	Agents    []TmuxAgent `json:"agents" nullable:"false" doc:"The coding agents that run in its panes. They are not sessions of tsynapse"`
}

type TmuxAgent struct {
	Name      string `json:"name" doc:"The program, such as claude or codex"`
	Title     string `json:"title,omitempty" doc:"What the program calls its session, which is the title of the pane"`
	Directory string `json:"directory,omitempty"`
}

type TmuxSessionList struct {
	Items    []TmuxSession `json:"items" nullable:"false" doc:"Of all connected computers that are trusted with terminals, the last used first"`
	Complete bool          `json:"complete" doc:"False when a computer did not answer in time"`

	SilentNodeIDs []string `json:"silentNodeIds,omitempty" nullable:"false" doc:"The computers that did not answer in time. Their sessions are missing, not ended"`
}

type TmuxChoice struct {
	SessionID string `json:"sessionId" pattern:"^[0-9]{1,20}-[0-9]{1,20}-[0-9]{1,20}$"`
	WindowID  string `json:"windowId,omitempty" pattern:"^[0-9]{1,20}$" doc:"The window to show. Without it, the one that the session shows"`
	Fits      bool   `json:"fits,omitempty" doc:"The window takes the size of this terminal although another screen has it open"`
}

type TerminalTmux struct {
	SessionID string `json:"sessionId"`
	Name      string `json:"name"`
	Others    int    `json:"others" minimum:"0" doc:"How many other screens have the session open"`
	Fits      bool   `json:"fits" doc:"Whether the window has the size of this terminal. If not, it keeps the size of another screen"`
}

type ChangeTerminalInput struct {
	PathInput
	Body struct {
		Tmux struct {
			WindowID string `json:"windowId,omitempty" pattern:"^[0-9]{1,20}$" doc:"The window to show, on every screen that has the session open"`
			Fits     *bool  `json:"fits,omitempty" doc:"Whether the window takes the size of this terminal although another screen has it open"`
		} `json:"tmux" doc:"Only for a terminal that shows a tmux session"`
	}
}

type TmuxSessionInput struct {
	NodeID    string `path:"nodeId" maxLength:"64"`
	SessionID string `path:"sessionId" pattern:"^[0-9]{1,20}-[0-9]{1,20}-[0-9]{1,20}$"`
}

func (s *Service) registerTmux(api huma.API) {
	huma.Register(api, core.Operation("list-tmux-sessions", http.MethodGet, "/tmux-sessions", tag, "List the tmux sessions that the owner of a computer started there", http.StatusOK), s.listTmuxSessions)
	huma.Register(api, core.Operation("end-tmux-session", http.MethodDelete, "/tmux-sessions/{nodeId}/{sessionId}", tag, "End a tmux session with everything that runs in it", http.StatusNoContent), s.endTmuxSession)
	huma.Register(api, core.Operation("change-terminal", http.MethodPatch, "/terminals/{terminalId}", tag, "Choose the tmux window that a terminal shows, and its size", http.StatusOK), s.changeTerminal)
}

func (s *Service) listTmuxSessions(ctx context.Context, _ *core.Empty) (*core.Output[TmuxSessionList], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[TmuxSessionList]{Body: s.tmuxSessions(ctx, owner)}, nil
}

func (s *Service) endTmuxSession(ctx context.Context, input *TmuxSessionInput) (*core.Empty, error) {
	if _, err := ownerOf(ctx); err != nil {
		return nil, err
	}
	return nil, s.endTmux(ctx, input.NodeID, input.SessionID)
}

func (s *Service) changeTerminal(ctx context.Context, input *ChangeTerminalInput) (*core.Output[Terminal], error) {
	owner, err := ownerOf(ctx)
	if err != nil {
		return nil, err
	}
	changed, err := s.changeTmux(ctx, owner, nodelink.TmuxChange{
		TerminalID: input.TerminalID,
		WindowID:   input.Body.Tmux.WindowID,
		Fits:       input.Body.Tmux.Fits,
	})
	if err != nil {
		return nil, err
	}
	return &core.Output[Terminal]{Body: changed}, nil
}
