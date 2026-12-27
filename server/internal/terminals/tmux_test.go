package terminals

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	workSession  = "4711-1766500000-3"
	otherSession = "4711-1766500000-4"
)

type tmuxComputer struct {
	mutex    sync.Mutex
	list     nodelink.TmuxList
	attached []nodelink.TmuxAttach
	ended    []string
	streams  chan *nodelink.Stream
	refuses  error
}

func (c *tmuxComputer) handlers() map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodTmuxList: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			c.mutex.Lock()
			defer c.mutex.Unlock()
			return c.list, nil
		},
		nodelink.MethodTmuxAttach: c.attach,
		nodelink.MethodTmuxChange: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var asked nodelink.TmuxChange
			if err := json.Unmarshal(body, &asked); err != nil {
				return nil, err
			}
			return nodelink.TmuxView{SessionID: workSession, Name: "work", Others: len(asked.WindowID), Fits: asked.Fits != nil && *asked.Fits}, nil
		},
		nodelink.MethodTmuxEnd: func(_ context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
			var asked nodelink.TmuxEnd
			if err := json.Unmarshal(body, &asked); err != nil {
				return nil, err
			}
			if asked.SessionID != workSession {
				return nil, nodelink.Errorf(nodelink.CodeNotFound, "the tmux session is gone")
			}
			c.mutex.Lock()
			defer c.mutex.Unlock()
			c.ended = append(c.ended, asked.SessionID)
			return nil, nil
		},
		nodelink.MethodTerminalClose: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) { return nil, nil },
	}
}

func (c *tmuxComputer) attach(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var asked nodelink.TmuxAttach
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, err
	}
	c.mutex.Lock()
	refusal := c.refuses
	if asked.Fits {
		refusal = nil
	}
	c.attached = append(c.attached, asked)
	c.mutex.Unlock()
	if refusal != nil {
		return nil, refusal
	}
	first := nodelink.TerminalOutput{
		Kept: &nodelink.TerminalPlace{},
		Tmux: &nodelink.TmuxView{SessionID: asked.SessionID, Name: "work\x1b[31m", Others: 1, Fits: asked.Fits},
	}
	if err := stream.Send(context.Background(), first); err != nil {
		return nil, err
	}
	c.streams <- stream
	<-ctx.Done()
	return nil, ctx.Err()
}

func newTmuxRig(t *testing.T, computer *tmuxComputer) *rig {
	t.Helper()
	computer.streams = make(chan *nodelink.Stream, 4)
	r := &rig{t: t}
	r.build(computer.handlers())
	return r
}

func (r *rig) tmuxSessions() TmuxSessionList {
	r.t.Helper()
	return coretest.Decode[TmuxSessionList](r.t, r.request(me, http.MethodGet, "/tmux-sessions", nil, http.StatusOK))
}

func (r *rig) attachTmux(choice map[string]any, want int) Terminal {
	r.t.Helper()
	answer := r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "columns": 60, "rows": 20, "tmux": choice}, want)
	return coretest.Decode[Terminal](r.t, answer)
}

func TestTmuxSessionsOfTheComputersAreListed(t *testing.T) {
	t.Parallel()
	early, late := time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC), time.Date(2026, 12, 24, 9, 0, 0, 0, time.UTC)
	computer := &tmuxComputer{list: nodelink.TmuxList{Sessions: []nodelink.TmuxSession{
		{ID: otherSession, Name: "old", ActiveAt: early, Attached: -3},
		{ID: workSession, Name: "work\x1b]0;x\a", CreatedAt: early, ActiveAt: late, Attached: 1, TerminalIDs: []string{"unknown"}, Windows: []nodelink.TmuxWindow{
			{ID: "7", Name: "main", IsActive: true, Panes: []nodelink.TmuxPane{
				{Running: "vim", Directory: "/work/other"},
				{IsActive: true, Running: "claude", Directory: "/work/app", Agent: "claude", Title: "✳ Fix\u202e the\nbuild" + strings.Repeat("x", 300)},
			}},
			{ID: "8; kill-server", Name: "odd"},
		}},
		{ID: "work", Name: "a name instead of an id"},
	}}}
	r := newTmuxRig(t, computer)
	r.linkAs("older", nil)
	list := r.tmuxSessions()
	if !list.Complete || len(list.SilentNodeIDs) != 0 || len(list.Items) != 2 || list.Items[0].ID != workSession || list.Items[1].Attached != 0 || list.Items[1].Windows == nil {
		t.Fatalf("the list is %+v", list)
	}
	work := list.Items[0]
	if work.Name != "work]0;x" || work.NodeID != nodeID || !work.ActiveAt.Equal(late) || work.Attached != 1 || work.TerminalIDs == nil || len(work.TerminalIDs) != 0 || len(work.Windows) != 1 {
		t.Fatalf("the session is %+v", work)
	}
	window := work.Windows[0]
	if !window.Active || window.Running != "claude" || window.Directory != "/work/app" || len(window.Agents) != 1 {
		t.Fatalf("the window is %+v", window)
	}
	if agent := window.Agents[0]; agent.Name != "claude" || !strings.HasPrefix(agent.Title, "✳ Fix thebuildxx") || len([]rune(agent.Title)) != longestTmuxName {
		t.Fatalf("the agent is %+v", agent)
	}
	r.request(nobody, http.MethodGet, "/tmux-sessions", nil, http.StatusForbidden)
}

func TestASilentComputerLeavesTheOthersInTheList(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t, &tmuxComputer{list: nodelink.TmuxList{Sessions: []nodelink.TmuxSession{{ID: workSession, Name: "work"}}}})
	r.linkAs("broken", map[string]nodelink.Handler{
		nodelink.MethodTmuxList: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return nil, nodelink.Errorf(nodelink.CodeInternal, "something broke")
		},
	})
	if list := r.tmuxSessions(); list.Complete || len(list.Items) != 1 || !slices.Equal(list.SilentNodeIDs, []string{"broken"}) {
		t.Fatalf("the list is %+v", list)
	}
}

func TestAnEmptyListIsAList(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t, &tmuxComputer{})
	body := string(r.request(me, http.MethodGet, "/tmux-sessions", nil, http.StatusOK))
	if !strings.Contains(body, `"items":[]`) {
		t.Fatalf("the answer is %s", body)
	}
}

func TestATerminalShowsATmuxSession(t *testing.T) {
	t.Parallel()
	computer := &tmuxComputer{}
	r := newTmuxRig(t, computer)
	opened := r.attachTmux(map[string]any{"sessionId": workSession, "windowId": "7"}, http.StatusCreated)
	if opened.Tmux == nil || *opened.Tmux != (TerminalTmux{SessionID: workSession, Name: "work[31m", Others: 1}) {
		t.Fatalf("the terminal shows %+v", opened.Tmux)
	}
	asked := computer.attached[0]
	if asked.SessionID != workSession || asked.WindowID != "7" || asked.Fits || asked.KeepAs != opened.ID || asked.Columns != 60 || asked.Rows != 20 {
		t.Fatalf("the computer was asked for %+v", asked)
	}
	computer.mutex.Lock()
	computer.list = nodelink.TmuxList{Sessions: []nodelink.TmuxSession{{ID: workSession, TerminalIDs: []string{opened.ID, "unknown"}}}}
	computer.mutex.Unlock()
	if shown := r.tmuxSessions().Items[0].TerminalIDs; !slices.Equal(shown, []string{opened.ID}) {
		t.Fatalf("the session is shown by %v", shown)
	}
	other := coretest.Decode[TmuxSessionList](t, r.request(stranger, http.MethodGet, "/tmux-sessions", nil, http.StatusOK))
	if shown := other.Items[0].TerminalIDs; len(shown) != 0 {
		t.Fatalf("another login sees the terminals %v", shown)
	}
	changed := coretest.Decode[Terminal](t, r.request(me, http.MethodPatch, "/terminals/"+opened.ID, map[string]any{"tmux": map[string]any{"fits": true, "windowId": "8"}}, http.StatusOK))
	if changed.Tmux == nil || !changed.Tmux.Fits || changed.Tmux.Others != 1 || changed.ID != opened.ID {
		t.Fatalf("after it was made to fit, the terminal is %+v", changed)
	}
	r.request(stranger, http.MethodPatch, "/terminals/"+opened.ID, map[string]any{"tmux": map[string]any{}}, http.StatusNotFound)
	news := nodelink.TmuxView{SessionID: workSession, Name: "renamed"}
	if err := until.Received(t, computer.streams).Send(t.Context(), nodelink.TerminalOutput{Tmux: &news}); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the terminal has its new name", func() bool {
		listed := coretest.Decode[TerminalList](t, r.request(me, http.MethodGet, "/terminals", nil, http.StatusOK))
		return listed.Items[0].Tmux.Name == "renamed"
	})
	r.request(me, http.MethodDelete, "/terminals/"+opened.ID, nil, http.StatusNoContent)
	r.wantAudit(audited(openAction, core.Succeeded), audited(closeAction, core.Succeeded))
}

func TestAnOldTmuxNeedsAYesToShrinkAWindow(t *testing.T) {
	t.Parallel()
	r := newTmuxRig(t, &tmuxComputer{refuses: nodelink.Errorf(nodelink.CodeWouldResize, "it would shrink")})
	answer := r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "tmux": map[string]any{"sessionId": workSession}}, http.StatusConflict)
	if !strings.Contains(string(answer), wouldResize) {
		t.Fatalf("the answer is %s", answer)
	}
	if opened := r.attachTmux(map[string]any{"sessionId": workSession, "fits": true}, http.StatusCreated); !opened.Tmux.Fits {
		t.Fatalf("after a yes the terminal shows %+v", opened.Tmux)
	}
}

func TestOnlyIdsReachTmux(t *testing.T) {
	t.Parallel()
	computer := &tmuxComputer{}
	r := newTmuxRig(t, computer)
	for _, choice := range []map[string]any{
		{"sessionId": "work"},
		{"sessionId": "$3"},
		{"sessionId": workSession + "; kill-server"},
		{"sessionId": workSession, "windowId": "@7"},
		{"sessionId": workSession, "windowId": "main"},
		{},
	} {
		r.attachTmux(choice, http.StatusUnprocessableEntity)
	}
	r.request(me, http.MethodDelete, "/tmux-sessions/"+nodeID+"/work", nil, http.StatusUnprocessableEntity)
	r.request(me, http.MethodPost, "/terminals", map[string]any{"deviceId": "phone", "tmux": map[string]any{"sessionId": workSession}}, http.StatusUnprocessableEntity)
	r.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "directory": "/tmp", "tmux": map[string]any{"sessionId": workSession}}, http.StatusUnprocessableEntity)
	if len(computer.attached) != 0 {
		t.Fatalf("the computer was asked for %+v", computer.attached)
	}
}

func TestEndingATmuxSessionIsAudited(t *testing.T) {
	t.Parallel()
	computer := &tmuxComputer{}
	r := newTmuxRig(t, computer)
	r.request(nobody, http.MethodDelete, "/tmux-sessions/"+nodeID+"/"+workSession, nil, http.StatusForbidden)
	r.request(me, http.MethodDelete, "/tmux-sessions/"+nodeID+"/"+workSession, nil, http.StatusNoContent)
	r.request(me, http.MethodDelete, "/tmux-sessions/"+nodeID+"/"+otherSession, nil, http.StatusNotFound)
	r.request(me, http.MethodDelete, "/tmux-sessions/elsewhere/"+workSession, nil, http.StatusServiceUnavailable)
	if !slices.Equal(computer.ended, []string{workSession}) {
		t.Fatalf("these ended: %v", computer.ended)
	}
	elsewhere := coretest.AuditEntry{Action: endTmuxAction, Target: "elsewhere", Outcome: core.Refused}
	r.wantAudit(audited(endTmuxAction, core.Succeeded), audited(endTmuxAction, core.Failed), elsewhere)
}

func TestOnlyATmuxTerminalIsFitted(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	opened, _ := r.open()
	r.request(me, http.MethodPatch, "/terminals/"+opened.ID, map[string]any{"tmux": map[string]any{}}, http.StatusConflict)
}
