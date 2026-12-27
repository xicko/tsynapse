package agenthooks

import (
	"context"
	"encoding/json"
	"errors"
	"io"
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
	teller.Pause = 5 * time.Millisecond
	teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, false }
	return hub, teller
}

func event(t *testing.T, fields map[string]string) Told {
	t.Helper()
	fields["session_id"], fields["cwd"] = session, "/home/me/shop"
	written, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	told, err := Read(strings.NewReader(string(written)))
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

func TestNoMessageOutlivesItsAgent(t *testing.T) {
	t.Parallel()
	transcript := filepath.Join(t.TempDir(), "talk.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, end := range map[string]func(stop func(), isThere *atomic.Bool){
		"a signal ends the helper": func(stop func(), _ *atomic.Bool) { stop() },
		"the agent is gone":        func(_ func(), isThere *atomic.Bool) { isThere.Store(false) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			hub, teller := desk(t)
			var isThere atomic.Bool
			isThere.Store(true)
			teller.Agent = func() func() bool { return isThere.Load }
			ctx, stop := context.WithCancel(t.Context())
			defer stop()
			ended := make(chan error, 1)
			go func() {
				ended <- teller.Tell(ctx, event(t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": transcript}))
			}()
			until.Equal(t, "what the hub heard", 1, func() int { return len(hub.states()) })
			end(stop, &isThere)
			if err := <-ended; err != nil {
				t.Fatal(err)
			}
			if want := []State{Waits, GoesOn}; !slices.Equal(hub.states(), want) {
				t.Fatalf("the hub heard %v, want %v", hub.states(), want)
			}
		})
	}
}

func TestAnEndThatTheHubDidNotHearIsToldByTheHelper(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	transcript := filepath.Join(t.TempDir(), "talk.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var isThere atomic.Bool
	isThere.Store(true)
	teller.Agent = func() func() bool { return isThere.Load }
	ended := make(chan error, 1)
	go func() {
		ended <- teller.Tell(t.Context(), event(t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": transcript}))
	}()
	until.Equal(t, "what the hub heard", 1, func() int { return len(hub.states()) })
	cut, stop := context.WithCancel(t.Context())
	stop()
	hub.isAway(true)
	if err := teller.Tell(cut, event(t, map[string]string{"hook_event_name": eventEnd})); !errors.Is(err, errAway) {
		t.Fatalf("the end of the session gives %v", err)
	}
	hub.isAway(false)
	isThere.Store(false)
	if err := <-ended; err != nil {
		t.Fatal(err)
	}
	if want := []State{Waits, GoesOn}; !slices.Equal(hub.states(), want) {
		t.Fatalf("the hub heard %v, want %v", hub.states(), want)
	}
}

type talk struct {
	t          *testing.T
	hub        *listener
	teller     *Teller
	transcript string
	helpers    sync.WaitGroup
}

func inTime(t *testing.T, test func(with *talk)) {
	t.Helper()
	folder := t.TempDir()
	transcript := filepath.Join(folder, "talk.jsonl")
	if err := os.WriteFile(transcript, []byte("{}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	synctest.Test(t, func(t *testing.T) {
		with := &talk{t: t, hub: &listener{}, transcript: transcript}
		with.teller = NewTeller(with.hub, folder)
		with.teller.Here = func(context.Context) (tmux.Place, bool) { return tmux.Place{}, false }
		with.teller.Agent = func() func() bool { return func() bool { return true } }
		test(with)
		with.helpers.Wait()
	})
}

func (w *talk) asks() {
	told := event(w.t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": w.transcript})
	w.helpers.Go(func() {
		if err := w.teller.Tell(w.t.Context(), told); err != nil {
			w.t.Error(err)
		}
	})
	until.StillAfter(time.Second)
}

func (w *talk) isAnswered() {
	w.t.Helper()
	if err := os.Chtimes(w.transcript, time.Now(), time.Now()); err != nil {
		w.t.Fatal(err)
	}
	until.StillAfter(2 * lookEvery)
}

func (w *talk) want(states ...State) {
	w.t.Helper()
	if heard := w.hub.states(); !slices.Equal(heard, states) {
		w.t.Fatalf("the hub heard %v, want %v", heard, states)
	}
}

func TestTheNextQuestionIsToldAfterAnAnswerThatTheHubMissed(t *testing.T) {
	t.Parallel()
	inTime(t, func(with *talk) {
		with.asks()
		with.hub.isAway(true)
		with.isAnswered()
		until.StillAfter(time.Minute)
		with.hub.isAway(false)
		with.asks()
		with.want(Waits, Waits)
		until.StillAfter(time.Hour)
		with.want(Waits, Waits)
		with.isAnswered()
		with.want(Waits, Waits, GoesOn)
	})
}

func TestTheHelperTriesUntilTheHubIsBack(t *testing.T) {
	t.Parallel()
	inTime(t, func(with *talk) {
		with.hub.isAway(true)
		with.asks()
		until.StillAfter(time.Hour)
		with.want()
		with.hub.isAway(false)
		until.StillAfter(2 * longestPauses * lookEvery)
		with.want(Waits)
		with.hub.isAway(true)
		with.isAnswered()
		until.StillAfter(time.Hour)
		with.hub.isAway(false)
		until.StillAfter(2 * longestPauses * lookEvery)
		with.want(Waits, GoesOn)
	})
}

func TestADoneThatTheHubMissedIsToldTheNextTime(t *testing.T) {
	t.Parallel()
	inTime(t, func(with *talk) {
		with.hub.isAway(true)
		done := event(with.t, map[string]string{"hook_event_name": eventNews, "notification_type": restsUnread})
		if err := with.teller.Tell(with.t.Context(), done); !errors.Is(err, errAway) {
			with.t.Fatalf("without the hub it gives %v", err)
		}
		with.hub.isAway(false)
		if err := with.teller.Tell(with.t.Context(), done); err != nil {
			with.t.Fatal(err)
		}
		with.want(Done)
	})
}

func TestTheNameComesFromTheTerminalAndHoldsNoSecret(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	for pane, want := range map[string]string{"✳ Fix the cart": "Fix the cart", "✳ Claude Code": "", "✳ password: Tr0ub4dor&3": "", "claude sell the shop": "", "desk": ""} {
		teller.Here = func(context.Context) (tmux.Place, bool) {
			return tmux.Place{SessionID: "1-2-3", WindowID: "4", Title: pane}, true
		}
		if err := teller.report(t.Context(), event(t, map[string]string{"hook_event_name": eventPrompt})); err != nil {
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
		if _, err := Read(strings.NewReader(input)); !errors.Is(err, errNoEvent) {
			t.Errorf("Read(%q) = %v", input, err)
		}
	}
}
