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
	teller.Window = func(context.Context, Told) (tmux.Spot, bool) { return tmux.Spot{}, false }
	return hub, teller
}

func event(t *testing.T, fields map[string]string) Told {
	t.Helper()
	return eventOf(t, Claude, fields)
}

func eventOf(t *testing.T, program string, fields map[string]string) Told {
	t.Helper()
	fields = maps.Clone(fields)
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
	if err := until.Received(t, ended); err != nil {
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
				teller.Window = func(context.Context, Told) (tmux.Spot, bool) { return tmux.Spot{}, false }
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
			teller.Window = func(context.Context, Told) (tmux.Spot, bool) { return tmux.Spot{}, true }
			teller.Shows = func(context.Context, Told, tmux.Spot) bool { return waiting.isShown.Load() }
			ended := make(chan error, 1)
			go func() {
				ended <- teller.Tell(ctx, event(t, map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": transcript}))
			}()
			until.Equal(t, "what the hub heard", 1, func() int { return len(hub.states()) })
			end(waiting)
			if err := until.Received(t, ended); err != nil {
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
		teller.Window = func(context.Context, Told) (tmux.Spot, bool) { return tmux.Spot{}, true }
		teller.Shows = func(context.Context, Told, tmux.Spot) bool { return time.Now().Before(closes) }
		if err := teller.Tell(t.Context(), eventOf(t, Codex, map[string]string{"hook_event_name": eventStopped})); err != nil {
			t.Fatal(err)
		}
	})
	if heard := hub.states(); len(heard) != 0 {
		t.Fatalf("the hub heard %v", heard)
	}
}

func TestANoteIsNeverSeenHalfWritten(t *testing.T) {
	t.Parallel()
	teller := NewTeller(&listener{}, t.TempDir())
	own := note{state: Waits, mark: "mine"}
	if err := teller.write("one", own); err != nil {
		t.Fatal(err)
	}
	written := make(chan error, 1)
	go func() {
		for range 300 {
			if err := teller.write("one", own); err != nil {
				written <- err
				return
			}
		}
		written <- nil
	}()
	for {
		select {
		case err := <-written:
			if err != nil {
				t.Fatal(err)
			}
			return
		default:
			if seen := teller.noted("one"); seen != own {
				t.Fatalf("while the note is written again it says %+v", seen)
			}
		}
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
	if err := until.Received(t, ended); err != nil {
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
	alive      atomic.Int32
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
		with.teller.Window = func(context.Context, Told) (tmux.Spot, bool) { return tmux.Spot{}, false }
		with.teller.Agent = func() func() bool { return func() bool { return true } }
		test(with)
		with.helpers.Wait()
	})
}

func (w *talk) asks() {
	w.happens(map[string]string{"hook_event_name": eventNews, "notification_type": needsYes, "transcript_path": w.transcript})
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

func (w *talk) happens(fields map[string]string) {
	told := event(w.t, fields)
	w.alive.Add(1)
	w.helpers.Go(func() {
		defer w.alive.Add(-1)
		if err := w.teller.Tell(w.t.Context(), told); err != nil {
			w.t.Error(err)
		}
	})
	until.StillAfter(time.Second)
}

func (w *talk) hubComesBack() {
	w.hub.isAway(false)
	until.StillAfter(2 * longestPauses * lookEvery)
}

func TestNothingOldStaysAfterTheHubWasAway(t *testing.T) {
	t.Parallel()
	done := map[string]string{"hook_event_name": eventNews, "notification_type": restsUnread}
	failed, prompt := map[string]string{"hook_event_name": eventFailed}, map[string]string{"hook_event_name": eventPrompt}
	for name, test := range map[string]struct {
		before []map[string]string
		during []map[string]string
		want   []State
	}{
		"done, after an answer that it missed":   {nil, []map[string]string{done}, []State{Waits, Done}},
		"failed, after an answer that it missed": {nil, []map[string]string{failed}, []State{Waits, Failed}},
		"a prompt after done":                    {[]map[string]string{done}, []map[string]string{prompt}, []State{Waits, Done, GoesOn}},
		"done and then the next prompt":          {nil, []map[string]string{done, prompt}, []State{Waits, GoesOn}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			inTime(t, func(with *talk) {
				with.asks()
				for _, fields := range test.before {
					with.happens(fields)
				}
				with.hub.isAway(true)
				with.isAnswered()
				for _, fields := range test.during {
					with.happens(fields)
				}
				until.StillAfter(2 * time.Hour)
				with.hubComesBack()
				with.want(test.want...)
				until.StillAfter(time.Hour)
				with.want(test.want...)
			})
		})
	}
}

func TestAQuestionIsTakenBackAfterADoneThatTheHubMissed(t *testing.T) {
	t.Parallel()
	inTime(t, func(with *talk) {
		with.asks()
		with.hub.isAway(true)
		with.happens(map[string]string{"hook_event_name": eventNews, "notification_type": restsUnread})
		with.hub.isAway(false)
		with.happens(map[string]string{"hook_event_name": eventEnd})
		until.StillAfter(time.Hour)
		with.want(Waits, GoesOn)
	})
}

func TestOnlyTheNewestHelperWaitsForTheHub(t *testing.T) {
	t.Parallel()
	inTime(t, func(with *talk) {
		with.asks()
		with.hub.isAway(true)
		for range 30 {
			with.happens(map[string]string{"hook_event_name": eventPrompt})
		}
		until.StillAfter(2 * lookEvery)
		if alive := with.alive.Load(); alive != 1 {
			with.t.Errorf("%d helpers wait for the hub, want 1", alive)
		}
		with.hubComesBack()
		with.want(Waits, GoesOn)
		if alive := with.alive.Load(); alive != 0 {
			with.t.Errorf("%d helpers are left after the hub came back", alive)
		}
	})
}

func TestTheNameComesFromTheTerminalAndHoldsNoSecret(t *testing.T) {
	t.Parallel()
	hub, teller := desk(t)
	for pane, want := range map[string]string{"✳ Fix the cart": "Fix the cart", "✳ Claude Code": "", "✳ password: Tr0ub4dor&3": "", "claude sell the shop": "", "Action Required | sell the shop | shop": ""} {
		teller.Window = func(context.Context, Told) (tmux.Spot, bool) {
			return tmux.Spot{SessionID: "1-2-3", WindowID: "4", Title: pane}, true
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

func TestTheNameOfCodexIsItsPromptAndStays(t *testing.T) {
	t.Parallel()
	for program, want := range map[string]string{Claude: "Fix the cart", Codex: ""} {
		if told := eventOf(t, program, map[string]string{"hook_event_name": eventPrompt, "session_title": "Fix the cart"}); told.Title != want {
			t.Errorf("%s is named %q, want %q", program, told.Title, want)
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
