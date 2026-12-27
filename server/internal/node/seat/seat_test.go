package seat

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

var quickPace = pace{
	look:    20 * time.Millisecond,
	retry:   5 * time.Millisecond,
	grace:   100 * time.Millisecond,
	quiet:   300 * time.Millisecond,
	longest: 600 * time.Millisecond,
	stable:  time.Hour,
}

type record struct {
	mutex sync.Mutex
	text  bytes.Buffer
}

func (r *record) Write(line []byte) (int, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.text.Write(line)
}

func (r *record) count(words string) int {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return strings.Count(r.text.String(), words)
}

type computer struct {
	t      *testing.T
	folder string

	mutex   sync.Mutex
	working map[string]int
	most    int
}

func newComputer(t *testing.T) *computer {
	return &computer{t: t, folder: filepath.Join(t.TempDir(), "settings"), working: map[string]int{}}
}

func inOwnTime(t *testing.T, test func(t *testing.T, c *computer)) {
	t.Helper()
	synctest.Test(t, func(t *testing.T) { test(t, newComputer(t)) })
}

func (c *computer) begin(name string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.working[name]++
	total := 0
	for _, count := range c.working {
		total += count
	}
	c.most = max(c.most, total)
}

func (c *computer) end(name string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.working[name]--
}

func (c *computer) works(name string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.working[name] > 0
}

type program struct {
	log   *record
	stop  context.CancelFunc
	ended chan error
}

func (c *computer) start(name string, kind Kind) *program {
	c.t.Helper()
	return c.startWith(name, kind, func(ctx context.Context) error {
		c.begin(name)
		defer c.end(name)
		<-ctx.Done()
		return nil
	})
}

func (c *computer) startWith(name string, kind Kind, work Work) *program {
	c.t.Helper()
	return c.startBeside(name, kind, work, nil)
}

func (c *computer) startBeside(name string, kind Kind, work Work, beside func(ctx context.Context)) *program {
	c.t.Helper()
	ctx, stop := context.WithCancel(c.t.Context())
	started := &program{log: &record{}, stop: stop, ended: make(chan error, 1)}
	seat := New(c.folder, Holder{Kind: kind, Hub: "http://" + name + ".test"}, slog.New(slog.NewTextHandler(started.log, nil)))
	seat.pace = quickPace
	seat.Beside(beside)
	go func() {
		started.ended <- seat.Run(ctx, work)
		close(started.ended)
	}()
	c.t.Cleanup(func() {
		stop()
		if err := until.Received(c.t, started.ended); err != nil {
			c.t.Log(err)
		}
	})
	return started
}

func (c *computer) wantOnlyOneAtATime() {
	c.t.Helper()
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.most > 1 {
		c.t.Fatalf("%d nodes worked at the same time", c.most)
	}
}

func TestTheSecondServiceWaitsForTheFirst(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		first := c.start("first", KindService)
		until.True(c.t, "the first works", func() bool { return c.works("first") })
		second := c.start("second", KindService)
		until.True(c.t, "the second says why it waits", func() bool {
			return second.log.count("another node of this computer is running") == 1
		})
		if second.log.count("holder=service hub=http://first.test") != 1 {
			t.Fatalf("the second does not name the first: %s", &second.log.text)
		}
		until.StillAfter(5 * quickPace.grace)
		if c.works("second") || second.log.count("another node") != 1 {
			t.Fatal("the second does not wait quietly")
		}
		first.stop()
		until.True(c.t, "the second takes over", func() bool { return c.works("second") })
		if second.log.count("this is the node of this computer now") != 1 {
			t.Fatal("the second does not say that it took over")
		}
		c.wantOnlyOneAtATime()
	})
}

func TestTheInstalledNodeWinsAgainstTheApp(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		app := c.start("app", KindApp)
		until.True(c.t, "the app works", func() bool { return c.works("app") })
		if ServiceRuns(c.folder) {
			t.Fatal("the node of the app counts as the service")
		}
		service := c.start("service", KindService)
		until.True(c.t, "the service works", func() bool { return c.works("service") })
		if !ServiceRuns(c.folder) {
			t.Fatal("nobody can see that the service runs")
		}
		until.True(c.t, "the app says why it waits", func() bool {
			return app.log.count("holder=service hub=http://service.test") == 1
		})
		service.stop()
		stopped := time.Now()
		until.True(c.t, "the app takes over again", func() bool { return c.works("app") })
		if waited := time.Since(stopped); waited < quickPace.quiet-2*quickPace.look {
			t.Fatalf("the app took over after %v, so it would do that for every restart of the service", waited)
		}
		c.wantOnlyOneAtATime()
	})
}

func TestARestartOfTheServiceDoesNotStartTheApp(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		service := c.start("service", KindService)
		until.True(c.t, "the service works", func() bool { return c.works("service") })
		app := c.start("app", KindApp)
		until.True(c.t, "the app waits", func() bool { return app.log.count("another node") > 0 })
		service.stop()
		until.True(c.t, "the service stops", func() bool { return !c.works("service") })
		until.StillAfter(quickPace.quiet / 4)
		c.start("service", KindService)
		until.True(c.t, "the service works again", func() bool { return c.works("service") })
		until.StillAfter(2 * quickPace.quiet)
		if c.works("app") || app.log.count("this is the node") != 0 {
			t.Fatal("the app took over in the meantime")
		}
	})
}

func TestWhatTheAppDoesBesideTheServiceEndsBeforeItTakesOver(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		service := c.start("service", KindService)
		until.True(c.t, "the service works", func() bool { return c.works("service") })
		var turns, overlaps atomic.Int32
		app := c.startBeside("app", KindApp, func(ctx context.Context) error {
			if c.works("beside") {
				overlaps.Add(1)
			}
			c.begin("app")
			defer c.end("app")
			<-ctx.Done()
			return nil
		}, func(ctx context.Context) {
			turns.Add(1)
			c.begin("beside")
			defer c.end("beside")
			<-ctx.Done()
			<-time.After(quickPace.look)
		})
		until.True(c.t, "the app works beside the service", func() bool { return c.works("beside") })
		service.stop()
		until.True(c.t, "the service stops", func() bool { return !c.works("service") })
		until.StillAfter(quickPace.quiet / 4)
		service = c.start("service", KindService)
		until.StillAfter(2 * quickPace.quiet)
		if turns.Load() != 1 || !c.works("beside") {
			t.Fatalf("a restart of the service began it %d times", turns.Load())
		}
		service.stop()
		until.True(c.t, "the app takes over", func() bool { return c.works("app") })
		if c.works("beside") || overlaps.Load() != 0 {
			t.Fatal("the app does both at the same time")
		}
		app.stop()
	})
}

func TestTheAppWaitsLongerAfterEveryShortTurn(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		c.start("app", KindApp)
		var waits []time.Duration
		for range 2 {
			until.True(c.t, "the app works", func() bool { return c.works("app") })
			service := c.start("service", KindService)
			until.True(c.t, "the service works", func() bool { return c.works("service") })
			service.stop()
			if err := until.Received(t, service.ended); err != nil {
				t.Fatal(err)
			}
			stopped := time.Now()
			until.True(c.t, "the app works again", func() bool { return c.works("app") })
			waits = append(waits, time.Since(stopped))
		}
		if waits[1] < quickPace.longest-2*quickPace.look || waits[0] > waits[1] {
			t.Fatalf("the app waited %v", waits)
		}
	})
}

func TestTheAppSaysThatItGaveWayAlsoWhenTheServiceIsGoneAlready(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		app := c.startWith("app", KindApp, func(ctx context.Context) error {
			c.begin("app")
			defer c.end("app")
			<-ctx.Done()
			<-time.After(quickPace.quiet / 2)
			return nil
		})
		until.True(c.t, "the app works", func() bool { return c.works("app") })
		service := c.start("service", KindService)
		until.StillAfter(2 * quickPace.look)
		service.stop()
		until.True(c.t, "the app ends its work", func() bool { return !c.works("app") })
		until.StillAfter(quickPace.quiet / 2)
		if c.works("app") || app.log.count("another node of this computer is running") != 1 {
			t.Fatalf("the app gave way and says nothing: %s", &app.log.text)
		}
	})
}

func TestTheAppSaysThatNobodyIsLinkedWhileItWaitsLonger(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		app := c.start("app", KindApp)
		for turn := range 2 {
			until.True(c.t, "the app works", func() bool { return c.works("app") })
			service := c.start("service", KindService)
			until.True(c.t, "the service works", func() bool { return c.works("service") })
			service.stop()
			until.True(c.t, "the service stops", func() bool { return !c.works("service") })
			until.StillAfter(quickPace.quiet - 2*quickPace.look)
			if app.log.count("the hub link is down") != 0 {
				t.Fatalf("in turn %d a restart of the service counts as its end", turn)
			}
		}
		until.StillAfter(4 * quickPace.look)
		if c.works("app") || app.log.count("the hub link is down") != 1 {
			t.Fatalf("nobody is linked, and the app does not say so: %s", &app.log.text)
		}
		before := app.log.count("another node of this computer is running")
		c.start("service", KindService)
		until.True(c.t, "the app sees that the service is back", func() bool {
			return app.log.count("another node of this computer is running") > before
		})
	})
}

func TestTheReasonOfTheWorkIsKept(t *testing.T) {
	t.Parallel()
	for _, kind := range []Kind{KindApp, KindService} {
		c := newComputer(t)
		broken := errors.New("broken")
		only := c.startWith("only", kind, func(context.Context) error { return broken })
		if err := until.Received(t, only.ended); !errors.Is(err, broken) {
			t.Fatalf("Run() of %s = %v", kind, err)
		}
	}
}

func TestANodeWithoutAFolderStillWorks(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		c.folder = filepath.Join("/dev/null", "settings")
		alone := c.start("alone", KindApp)
		until.True(c.t, "the node works", func() bool { return c.works("alone") })
		if alone.log.count("cannot find out if another one runs here") != 1 {
			t.Fatal("the log does not say that the lock is missing")
		}
	})
}

func TestANodeThatWaitsCanBeStopped(t *testing.T) {
	t.Parallel()
	inOwnTime(t, func(t *testing.T, c *computer) {
		c.start("first", KindService)
		until.True(c.t, "the first works", func() bool { return c.works("first") })
		for _, kind := range []Kind{KindApp, KindService} {
			waiting := c.start("waiting", kind)
			until.True(c.t, "it waits", func() bool { return waiting.log.count("another node") == 1 })
			waiting.stop()
			if err := until.Received(t, waiting.ended); err != nil {
				t.Fatalf("Run() = %v", err)
			}
		}
	})
}
