package news

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/until"
)

type reading struct {
	*readings
	mutex   sync.Mutex
	idleFor time.Duration
	refuse  error
	tries   int
	told    []string
}

func nothingWasRead() *readings {
	return &readings{board: newBoard(), logger: slog.New(slog.DiscardHandler), wake: make(chan struct{}, 1)}
}

func openReading(t *testing.T) *reading {
	t.Helper()
	r := &reading{}
	r.readings = &readings{
		board: newBoard(),
		idleTime: func(context.Context) (time.Duration, error) {
			return r.idleFor, nil
		},
		send: func(_ context.Context, items readItems) error {
			r.mutex.Lock()
			defer r.mutex.Unlock()
			r.tries++
			if r.refuse != nil {
				return r.refuse
			}
			for _, one := range items.Items {
				r.told = append(r.told, one.Key)
			}
			return nil
		},
		logger: slog.New(slog.DiscardHandler),
		wake:   make(chan struct{}, 1),
	}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() {
		defer close(ended)
		_ = r.run(ctx)
	}()
	t.Cleanup(func() {
		stop()
		<-ended
	})
	return r
}

func (r *reading) refuses(reason error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.refuse = reason
}

func (r *reading) hears(t *testing.T, lines ...string) {
	t.Helper()
	listen(strings.NewReader(strings.Join(lines, "\n")+"\n"), r.logger, func(line said) { r.hear(t.Context(), line) })
	synctest.Wait()
}

func (r *reading) wants(t *testing.T, want ...string) {
	t.Helper()
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if !slices.Equal(r.told, want) {
		t.Fatalf("the hub heard of %v, want %v", r.told, want)
	}
	r.told = nil
}

func TestTheHubHearsWhatWasReadHere(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		r.board.put("note:1", []mark{{name: "note:1"}})
		r.board.put("with file:1", []mark{{name: "file:1"}, {name: "file:2"}, {name: "file:3"}})
		r.board.withdraw([]withdrawal{{Key: "file:2", WithdrawnAt: time.Now()}})
		r.hears(t, `{"opened":"note:1"}`, "nonsense", `{}`, `{"closed":"with file:1"}`)
		r.wants(t, "note:1", "file:1", "file:3")
		r.hears(t, `{"closed":"note:2"}`, `{"closed":"with file:1"}`)
		r.wants(t, "note:2")
	})
}

func TestARequestAndAFileOfThisComputerAreNeverCalledRead(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		r.board.put("approval:1", []mark{{name: "approval:1"}})
		r.hears(t, `{"closed":"approval:1"}`, `{"opened":"approval:1"}`, `{"opened":"approval:2"}`, `{"opened":"arrival:1"}`)
		if r.tries != 0 {
			t.Fatalf("the hub was told %d times", r.tries)
		}
	})
}

func TestWhatVanishesWhileNobodyIsHereWasNotRead(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		r.idleFor = awayAfter
		r.hears(t, `{"closed":"note:1"}`, `{"opened":"note:2"}`)
		r.wants(t, "note:2")
	})
}

func TestTheHubHearsItLaterWhenItIsAway(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		r.refuses(errors.New("away"))
		r.hears(t, `{"opened":"note:1"}`, `{"opened":"session:1"}`)
		until.StillAfter(sendAgain * 3 / 2)
		r.wants(t)
		r.refuses(nil)
		r.board.put("session:1", []mark{{name: "session:1", at: time.Now()}})
		until.StillAfter(sendAgain)
		r.wants(t, "note:1")
	})
}

func TestAnOldHubIsToldOnce(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		r.refuses(node.ErrUnknownPath)
		r.hears(t, `{"opened":"note:1"}`)
		until.StillAfter(time.Hour)
		if r.tries != 1 {
			t.Fatalf("told %d times", r.tries)
		}
	})
}

func TestTheAppIsReadToTheEnd(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		r := openReading(t)
		reading, writing := io.Pipe()
		ended := make(chan struct{})
		go func() {
			defer close(ended)
			listen(reading, r.logger, func(line said) { r.hear(t.Context(), line) })
		}()
		if _, err := io.WriteString(writing, strings.Repeat("x", 1<<20)+"\n"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		select {
		case <-ended:
			t.Fatal("a long line looks like the end of the app")
		default:
		}
		if err := writing.Close(); err != nil {
			t.Fatal(err)
		}
		<-ended
	})
}
