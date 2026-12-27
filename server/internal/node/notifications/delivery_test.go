package notifications

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type call struct {
	title    string
	postedAt time.Time
	at       time.Time
}

type fakeHub struct {
	mutex  sync.Mutex
	calls  []call
	answer func(ctx context.Context, title string) error
}

func (h *fakeHub) Call(ctx context.Context, method string, parameters, _ any) error {
	if method == nodelink.MethodNotificationsMirrorBatch {
		return nodelink.Errorf(nodelink.CodeUnknownMethod, "this hub is older")
	}
	sent, found := parameters.(nodelink.MirroredNotification)
	if method != nodelink.MethodNotificationsMirror || !found {
		return errors.New("this is not a notification")
	}
	h.mutex.Lock()
	h.calls = append(h.calls, call{title: sent.Title, postedAt: sent.PostedAt, at: time.Now()})
	answer := h.answer
	h.mutex.Unlock()
	if answer == nil {
		return nil
	}
	return answer(ctx, sent.Title)
}

func (h *fakeHub) titles() []string {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	found := make([]string, 0, len(h.calls))
	for _, call := range h.calls {
		found = append(found, call.title)
	}
	return found
}

type logs struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (l *logs) Write(line []byte) (int, error) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.text.Write(line)
}

func (l *logs) String() string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return l.text.String()
}

func (l *logs) reasons(t *testing.T) []string {
	t.Helper()
	var found []string
	for line := range strings.Lines(l.String()) {
		var entry struct{ Msg, Reason string }
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatal(err)
		}
		found = append(found, strings.TrimSuffix(entry.Msg+": "+entry.Reason, ": "))
	}
	return found
}

func loggedExecutor(found source) (*Executor, *logs) {
	written := &logs{}
	return newExecutor(found, nil, slog.New(slog.NewJSONHandler(written, nil))), written
}

func (e *Executor) linkTo(t *testing.T, hub *fakeHub) (unlink func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- e.Run(ctx, hub) }()
	synctest.Wait()
	return sync.OnceFunc(func() {
		cancel()
		if err := <-finished; err != nil {
			t.Errorf("Run() = %v, which would drop the hub link", err)
		}
	})
}

func message(title string) posted {
	return posted{appID: "org.example.Chat", title: title, body: "code 123456", at: time.Now()}
}

func pass(duration time.Duration) {
	until.StillAfter(duration)
}

func wantTitles(t *testing.T, hub *fakeHub, want ...string) {
	t.Helper()
	if got := hub.titles(); !slices.Equal(got, want) {
		t.Fatalf("the hub got %q, want %q", got, want)
	}
}

func TestDeliversAtOnceAndInOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		executor.accept(message("before the link"))
		hub := &fakeHub{}
		defer executor.linkTo(t, hub)()
		executor.accept(message("one"))
		executor.accept(message("two"))
		synctest.Wait()
		wantTitles(t, hub, "before the link", "one", "two")
		pass(time.Hour)
		wantTitles(t, hub, "before the link", "one", "two")
	})
}

func TestAMessageOfAnHourWithoutTheHubKeepsItsTime(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		posted := time.Now()
		executor.accept(message("early"))
		pass(time.Hour)
		hub := &fakeHub{}
		executor.linkTo(t, hub)()
		wantTitles(t, hub, "early")
		if !hub.calls[0].postedAt.Equal(posted) {
			t.Fatalf("posted at %v, want %v", hub.calls[0].postedAt, posted)
		}
	})
}

func TestALostAnswerIsAskedForAgainAfterTheNextLink(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		executor.accept(message("one"))
		executor.accept(message("two"))
		dropped := &fakeHub{answer: func(ctx context.Context, _ string) error { <-ctx.Done(); return ctx.Err() }}
		executor.linkTo(t, dropped)()
		wantTitles(t, dropped, "one")
		pass(time.Minute)
		hub := &fakeHub{}
		executor.linkTo(t, hub)()
		wantTitles(t, hub, "one", "two")
		if !hub.calls[0].postedAt.Equal(dropped.calls[0].postedAt) {
			t.Fatal("the second try has another time, so the hub would store it twice")
		}
	})
}

func TestWaitsWhileTheHubCannotTakeIt(t *testing.T) {
	for name, refusal := range map[string]error{
		"a hub that does not know the device": nodelink.Errorf(nodelink.CodeNotFound, "not known yet"),
		"a hub that withholds the capability": nodelink.Errorf(nodelink.CodeForbidden, "not for this node"),
		"an older hub":                        nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown"),
		"a hub that is busy":                  nodelink.Errorf(nodelink.CodeUnavailable, "later"),
		"a link that breaks":                  nodelink.ErrDisconnected,
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				executor, written := loggedExecutor(nil)
				executor.accept(message("one"))
				executor.accept(message("two"))
				ready := time.Now().Add(10 * time.Minute)
				hub := &fakeHub{answer: func(context.Context, string) error {
					if time.Now().Before(ready) {
						return refusal
					}
					return nil
				}}
				defer executor.linkTo(t, hub)()
				pass(12 * time.Minute)
				got := hub.titles()
				if len(got) < 10 || len(got) > 25 {
					t.Fatalf("tried %d times in ten minutes", len(got))
				}
				if want := []string{"one", "one", "two"}; !slices.Equal(got[len(got)-3:], want) {
					t.Fatalf("ended with %q, want %q", got[len(got)-3:], want)
				}
				if count := strings.Count(written.String(), "\n"); count != 1 {
					t.Fatalf("logged %d lines for one problem: %s", count, written)
				}
			})
		})
	}
}

func TestAnInvalidNotificationIsDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, written := loggedExecutor(nil)
		hub := &fakeHub{answer: func(_ context.Context, title string) error {
			if title == "bad" {
				return nodelink.Errorf(nodelink.CodeInvalid, "the notification is not valid")
			}
			return nil
		}}
		defer executor.linkTo(t, hub)()
		executor.accept(message("bad"))
		executor.accept(message("good"))
		pass(time.Hour)
		wantTitles(t, hub, "bad", "good")
		if !strings.Contains(written.String(), "refused") {
			t.Fatalf("the log does not mention the refusal: %s", written)
		}
	})
}

func TestAnErrorOfTheHubDoesNotHoldUpTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		executor.accept(message("breaks"))
		executor.accept(message("two"))
		executor.accept(message("three"))
		hub := &fakeHub{answer: func(_ context.Context, title string) error {
			if title == "breaks" {
				return nodelink.Errorf(nodelink.CodeInternal, "the hub could not do this")
			}
			return nil
		}}
		defer executor.linkTo(t, hub)()
		pass(1500 * time.Millisecond)
		wantTitles(t, hub, "breaks", "two", "three", "breaks")
		pass(longestWait + time.Hour)
		if entries := titles(executor.outbox); len(entries) != 0 {
			t.Fatalf("kept %v for more than %s", entries, longestWait)
		}
	})
}

func TestAFloodReachesTheHubSlowly(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		hub := &fakeHub{}
		unlink := executor.linkTo(t, hub)
		flood := func(count int) {
			for number := range count {
				executor.accept(posted{appID: "loud", title: "loud " + strconv.Itoa(number), at: time.Now()})
				pass(time.Millisecond)
			}
		}
		flood(1_000)
		executor.accept(message("a real one"))
		flood(1_000)
		if got := len(hub.titles()); got > mostAtOnce+1 {
			t.Fatalf("the hub got %d notifications within two seconds", got)
		}
		unlink()
		defer executor.linkTo(t, hub)()
		if got := len(hub.titles()); got > mostAtOnce+1 {
			t.Fatalf("a new link let %d notifications through", got)
		}
		pass(betweenTurns)
		if !slices.Contains(hub.titles(), "a real one") {
			t.Fatalf("the flood hides the message of another app: %q", hub.titles()[mostAtOnce:])
		}
		pass((mostAtOnceOfApp + 2) * betweenTurns)
		if got, want := len(hub.titles()), mostAtOnce+mostAtOnceOfApp+4; got > want || len(titles(executor.outbox)) != 0 {
			t.Fatalf("the hub got %d notifications and %d still wait, want at most %d and none", got, len(titles(executor.outbox)), want)
		}
	})
}

func TestASilentHubIsAskedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		executor.accept(message("one"))
		silent := true
		hub := &fakeHub{answer: func(ctx context.Context, _ string) error {
			if !silent {
				return nil
			}
			silent = false
			<-ctx.Done()
			return ctx.Err()
		}}
		defer executor.linkTo(t, hub)()
		pass(callTimeout + firstDelay)
		wantTitles(t, hub, "one", "one")
	})
}

type step struct {
	after time.Duration
	posts []string
	fails string
}

type scriptedSource struct{ steps []step }

func (s *scriptedSource) watch(ctx context.Context, ready func(), post func(posted)) error {
	current := step{after: 48 * time.Hour}
	if len(s.steps) > 0 {
		current, s.steps = s.steps[0], s.steps[1:]
	}
	if len(current.posts) > 0 {
		ready()
	}
	for _, title := range current.posts {
		post(message(title))
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(current.after):
		return errors.New(current.fails)
	}
}

func (e *Executor) watching(t *testing.T) (stop func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	finished := make(chan struct{})
	go func() { e.Watch(ctx); close(finished) }()
	synctest.Wait()
	return func() { cancel(); until.Received(t, finished) }
}

func TestAReaderThatEndsIsStartedAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		script := &scriptedSource{steps: []step{
			{posts: []string{"one"}, fails: "the session bus closed the connection"},
			{fails: "not reachable"},
			{fails: "not reachable"},
			{fails: "not reachable"},
			{posts: []string{"two"}, after: time.Hour, fails: "the session bus closed the connection"},
			{posts: []string{"three"}, after: time.Hour},
		}}
		executor, written := loggedExecutor(script)
		stop := executor.watching(t)
		pass(time.Hour + time.Minute)
		stop()
		if got, want := titles(executor.outbox), []string{"one", "two", "three"}; !slices.Equal(got, want) {
			t.Fatalf("saw %q, want %q", got, want)
		}
		want := []string{
			"a capability is off: the session bus closed the connection",
			"a capability is off: not reachable",
			"a capability is on again",
			"a capability is off: the session bus closed the connection",
			"a capability is on again",
		}
		if got := written.reasons(t); !slices.Equal(got, want) {
			t.Fatalf("logged %q, want %q", got, want)
		}
	})
}

func TestAReaderThatNeverWorksIsNotStartedInALoop(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		script := &scriptedSource{}
		for range 1_000 {
			script.steps = append(script.steps, step{fails: "not reachable"})
		}
		executor, _ := loggedExecutor(script)
		stop := executor.watching(t)
		pass(time.Hour)
		stop()
		if tries := 1_000 - len(script.steps); tries < 60 || tries > 70 {
			t.Fatalf("tried %d times in an hour", tries)
		}
	})
}

func TestTheOutboxExpiresWithoutAHub(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(&scriptedSource{steps: []step{{posts: []string{"one"}, after: 2 * longestWait}}})
		stop := executor.watching(t)
		defer stop()
		pass(longestWait - time.Minute)
		if len(titles(executor.outbox)) != 1 {
			t.Fatal("dropped too early")
		}
		pass(2 * time.Minute)
		if len(titles(executor.outbox)) != 0 {
			t.Fatal("private text stays in memory although nobody asks for it")
		}
	})
}

func TestTheLogHoldsNoText(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, written := loggedExecutor(&scriptedSource{steps: []step{{posts: []string{"Ann"}, fails: "closed"}}})
		executor.logger = slog.New(slog.NewJSONHandler(written, &slog.HandlerOptions{Level: slog.LevelDebug}))
		stop := executor.watching(t)
		defer stop()
		refusals := []error{
			nodelink.Errorf(nodelink.CodeUnavailable, "later"),
			nodelink.Errorf(nodelink.CodeInternal, "broken"),
			nodelink.Errorf(nodelink.CodeInvalid, "the notification is not valid"),
		}
		hub := &fakeHub{answer: func(context.Context, string) error {
			refusal := refusals[0]
			refusals = refusals[1:]
			return refusal
		}}
		defer executor.linkTo(t, hub)()
		pass(time.Minute)
		if len(refusals) != 0 || written.String() == "" {
			t.Fatalf("%d refusals were not used, the log is %q", len(refusals), written)
		}
		for _, private := range []string{"Ann", "123456", "org.example.Chat"} {
			if strings.Contains(written.String(), private) {
				t.Errorf("the log holds %q: %s", private, written)
			}
		}
	})
}

func TestQuickReconnectsSendEachNotificationOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor, _ := loggedExecutor(nil)
		hub := &fakeHub{}
		for number := range 20 {
			unlink := executor.linkTo(t, hub)
			executor.accept(message(strconv.Itoa(number)))
			synctest.Wait()
			unlink()
		}
		if got := hub.titles(); len(got) != 20 {
			t.Fatalf("the hub got %d notifications, want 20: %q", len(got), got)
		}
	})
}
