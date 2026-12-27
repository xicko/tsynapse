package idle

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/systemlibrary"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestAMacSaysWhenItWasLastUsed(t *testing.T) {
	t.Parallel()
	first, err := Look(t.Context())
	if err != nil || first.Unused <= 0 {
		t.Fatalf("Look() = %+v, %v", first, err)
	}
	if again, err := Look(t.Context()); err != nil || again.Unused == first.Unused {
		t.Fatalf("Look() = %+v, %v after %+v", again, err, first)
	}
}

func TestAnotherAccountIsNotAtTheScreen(t *testing.T) {
	t.Parallel()
	registry, err := openRegistry()
	if err != nil {
		t.Fatal(err)
	}
	if nobody := -2; registry.shows(nobody) {
		t.Fatal("an account that does not exist is at the screen")
	}
}

func TestTheLockIsHeardUntilTheEnd(t *testing.T) {
	t.Parallel()
	var post func(name string) uint32
	if err := systemlibrary.Open(systemlibrary.System, map[string]any{"notify_post": &post}); err != nil {
		t.Fatal(err)
	}
	locks := fmt.Sprintf("com.xicko.tsynapse.test.%d.locks", os.Getpid())
	opens := fmt.Sprintf("com.xicko.tsynapse.test.%d.opens", os.Getpid())
	ctx, stop := context.WithCancel(t.Context())
	heard, ended := make(chan struct{}, 100), make(chan error, 1)
	go func() { ended <- hear(ctx, []string{locks, opens}, func() { heard <- struct{}{} }) }()
	for _, name := range []string{locks, opens} {
		until.True(t, "the signal is heard", func() bool {
			post(name)
			select {
			case <-heard:
				return true
			case <-time.After(10 * time.Millisecond):
				return false
			}
		})
	}
	stop()
	if err := until.Received(t, ended); !errors.Is(err, context.Canceled) {
		t.Fatalf("hear() = %v", err)
	}
}

func TestTheRealSignalsCanBeFollowed(t *testing.T) {
	t.Parallel()
	ctx, stop := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer stop()
	if err := Follow(ctx, func() {}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Follow() = %v", err)
	}
}

func BenchmarkOneLook(b *testing.B) {
	for b.Loop() {
		if _, err := Look(b.Context()); err != nil {
			b.Fatal(err)
		}
	}
}
