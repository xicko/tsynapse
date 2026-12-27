package agenthooks

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/until"
)

const session = "0a1b2c3d-0000-4000-8000-000000000001"

type listener struct {
	mutex sync.Mutex
	heard []report
	away  bool
}

func (l *listener) Do(_ context.Context, call node.Call) (*http.Response, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	if l.away {
		return nil, errors.New("no network")
	}
	var said report
	if err := json.NewDecoder(call.Body).Decode(&said); err != nil || call.Method != http.MethodPut || call.Path != route+session {
		return nil, errors.New("not a report")
	}
	l.heard = append(l.heard, said)
	return &http.Response{StatusCode: http.StatusNoContent, Body: io.NopCloser(strings.NewReader(""))}, nil
}

func (l *listener) isAway(away bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.away = away
}

func (l *listener) states() (states []State) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	for _, one := range l.heard {
		states = append(states, one.State)
	}
	return states
}

func desk(t *testing.T) (*listener, *Teller) {
	t.Helper()
	hub := &listener{}
	teller := NewTeller(hub, t.TempDir())
	teller.Pause, teller.Settle = 5*time.Millisecond, 5*time.Millisecond
	teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, false }
	return hub, teller
}

func event(t *testing.T, fields map[string]string) Told {
	t.Helper()
	return eventOf(t, Claude, fields)
}

func eventOf(t *testing.T, program string, fields map[string]string) Told {
	t.Helper()
	fields["session_id"], fields["cwd"] = session, "/home/me/shop"
	written, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	told, err := Read(program, strings.NewReader(string(written)))
	if err != nil {
		t.Fatal(err)
	}
	return told
}

func TestAnAgentTellsOnlyWhatIsNew(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	for _, step := range []map[string]string{
		{"hook_event_name": eventPrompt},
		{"hook_event_name": eventNews, "notification_type": restsUnread},
		{"hook_event_name": eventNews, "notification_type": restsUnread},
		{"hook_event_name": eventPrompt},
		{"hook_event_name": eventFailed, "agent_id": "helper"},
		{"hook_event_name": eventFailed},
		{"hook_event_name": eventNews, "notification_type": restsUnread},
		{"hook_event_name": eventEnd},
		{"hook_event_name": "Stop"},
	} {
		if err := teller.Tell(t.Context(), event(t, step)); err != nil {
			t.Fatal(err)
		}
	}
	if want := []State{Done, GoesOn, Failed, GoesOn}; !slices.Equal(hub.states(), want) {
		t.Fatalf("the hub heard %v, want %v", hub.states(), want)
	}
	if left, err := os.ReadDir(teller.Folder); err != nil || len(left) != 0 {
		t.Fatalf("%v is left: %v", left, err)
	}
}

func TestAnAnswerInTheTerminalTakesTheMessageBack(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	transcript := filepath.Join(t.TempDir(), "talk.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() {
		ended <- teller.Tell(t.Context(), event(t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": transcript}))
	}()
	until.Equal(t, "what the hub heard", 1, func() int { return len(hub.states()) })
	if err := os.Chtimes(transcript, time.Now(), time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	if want := []State{Waits, GoesOn}; !slices.Equal(hub.states(), want) {
		t.Fatalf("the hub heard %v, want %v", hub.states(), want)
	}
}

func TestCodexIsToldOnlyWhenNobodyAnswersSoon(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		event   string
		answers time.Duration
		silent  time.Duration
		want    []State
	}{
		"a question that waits":          {eventAsked, time.Hour, afterQuestion, []State{Waits}},
		"a question with an answer":      {eventAsked, afterQuestion / 2, time.Minute, nil},
		"an answer that nobody reads":    {eventStopped, time.Hour, afterAnswer, []State{Done}},
		"an answer with the next prompt": {eventStopped, afterAnswer / 2, time.Hour, nil},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			transcript := filepath.Join(t.TempDir(), "talk.jsonl")
			if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			hub, folder := &listener{}, t.TempDir()
			synctest.Test(t, func(t *testing.T) {
				teller := NewTeller(hub, folder)
				teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, false }
				told := eventOf(t, Codex, map[string]string{"hook_event_name": test.event, "transcript_path": transcript})
				ctx, stop := context.WithCancel(t.Context())
				ended := make(chan error, 1)
				go func() { ended <- teller.Tell(ctx, told) }()
				time.AfterFunc(test.answers, func() {
					if err := os.Chtimes(transcript, time.Now(), time.Now()); err != nil {
						t.Error(err)
					}
				})
				until.StillAfter(test.silent - time.Second)
				if early := hub.states(); len(early) != 0 {
					t.Errorf("the hub heard %v too early", early)
				}
				until.StillAfter(2 * lookEvery)
				if heard := hub.states(); !slices.Equal(heard, test.want) {
					t.Errorf("the hub heard %v, want %v", heard, test.want)
				}
				stop()
				if err := <-ended; err != nil {
					t.Error(err)
				}
			})
		})
	}
}

type fate struct {
	stop     func()
	hasAgent atomic.Bool
	isShown  atomic.Bool
}

func TestNoMessageOutlivesItsAgent(t *testing.T) {
	t.Parallel()
	transcript := filepath.Join(t.TempDir(), "talk.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, end := range map[string]func(waiting *fate){
		"a signal ends the helper": func(waiting *fate) { waiting.stop() },
		"the agent is gone":        func(waiting *fate) { waiting.hasAgent.Store(false) },
		"its window is closed":     func(waiting *fate) { waiting.isShown.Store(false) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			hub, teller := desk(t)
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			waiting := &fate{stop: stop}
			waiting.hasAgent.Store(true)
			waiting.isShown.Store(true)
			teller.Agent = func() func() bool { return waiting.hasAgent.Load }
			teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, waiting.isShown.Load() }
			ended := make(chan error, 1)
			go func() {
				ended <- teller.Tell(ctx, event(t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": transcript}))
			}()
			until.Equal(t, "what the hub heard", 1, func() int { return len(hub.states()) })
			end(waiting)
			if err := <-ended; err != nil {
				t.Fatal(err)
			}
			if want := []State{Waits, GoesOn}; !slices.Equal(hub.states(), want) {
				t.Fatalf("the hub heard %v, want %v", hub.states(), want)
			}
		})
	}
}

func TestADoneAgentWhoseWindowWasClosedIsSilent(t *testing.T) {
	t.Parallel()
	hub, folder := &listener{}, t.TempDir()
	synctest.Test(t, func(t *testing.T) {
		teller := NewTeller(hub, folder)
		closes := time.Now().Add(afterAnswer / 2)
		teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, time.Now().Before(closes) }
		if err := teller.Tell(t.Context(), eventOf(t, Codex, map[string]string{"hook_event_name": eventStopped})); err != nil {
			t.Fatal(err)
		}
	})
	if heard := hub.states(); len(heard) != 0 {
		t.Fatalf("the hub heard %v", heard)
	}
}

func TestTheNameComesFromTheTerminalAndHoldsNoSecret(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	for pane, want := range map[string]string{"✳ Fix the cart": "Fix the cart", "✳ Claude Code": "", "please fix the cart | shop": "please fix the cart", "shop": "", "password: Tr0ub4dor&3": ""} {
		teller.Here = func(context.Context) (tmux.Place, bool) {
			return tmux.Place{SessionID: "1-2-3", WindowID: "4", Title: pane}, true
		}
		if err := teller.tellOnce(t.Context(), event(t, map[string]string{"hook_event_name": eventPrompt}), GoesOn); err != nil {
			t.Fatal(err)
		}
		said := hub.heard[len(hub.heard)-1]
		if said.Title != want || said.Project != "shop" || said.Tmux == nil || *said.Tmux != (place{SessionID: "1-2-3", WindowID: "4"}) {
			t.Errorf("%q is told as %+v", pane, said)
		}
	}
}

func TestWhatIsNoEventIsRefused(t *testing.T) {
	t.Parallel()
	for _, input := range []string{"", "[]", `{"hook_event_name":"Notification"}`, `{"session_id":"../../etc"}`} {
		if _, err := Read(Claude, strings.NewReader(input)); !errors.Is(err, errNoEvent) {
			t.Errorf("Read(%q) = %v", input, err)
		}
	}
}
