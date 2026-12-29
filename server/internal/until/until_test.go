package until

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

type listener struct {
	testing.TB
	heard string
}

func (l *listener) Helper() {}

func (l *listener) Fatal(values ...any) {
	l.heard = fmt.Sprint(values...)
	runtime.Goexit()
}

func heardFrom(wait func(t testing.TB)) string {
	heard := &listener{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		wait(heard)
	}()
	<-done
	return heard.heard
}

func TestWhatComesLateIsSeen(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		began := time.Now()
		isLate := func() bool { return time.Since(began) >= enough-longestPause }
		True(t, "it comes", isLate)
		if took := time.Since(began); took > enough {
			t.Fatalf("seen after %s", took)
		}
	})
}

func TestWhatNeverComesIsNamed(t *testing.T) {
	t.Parallel()
	for want, wait := range map[string]func(t testing.TB){
		" in vain: the hub is ready": func(t testing.TB) {
			True(t, "the hub is ready", func() bool { return false })
		},
		" in vain: the last answer was 503": func(t testing.TB) {
			answer := 0
			TrueOr(t, func() bool { answer = 503; return false }, func() string { return fmt.Sprintf("the last answer was %d", answer) })
		},
		" in vain for this channel": func(t testing.TB) {
			Received(t, make(chan int))
		},
		" in vain: the state is asleep, want awake": func(t testing.TB) {
			Equal(t, "the state", "awake", func() string { return "asleep" })
		},
	} {
		synctest.Test(t, func(t *testing.T) {
			if got := heardFrom(wait); !strings.HasPrefix(got, "waited ") || !strings.Contains(got, want) {
				t.Errorf("%q, want %q in it", got, want)
			}
		})
	}
}

func TestWhatIsSentOrClosedIsReceived(t *testing.T) {
	t.Parallel()
	numbers := make(chan int, 1)
	numbers <- 7
	close(numbers)
	if first, second := Received(t, numbers), Received(t, numbers); first != 7 || second != 0 {
		t.Fatalf("received %d and %d", first, second)
	}
}

func TestABusyComputerGetsMoreTimeAndIsNamed(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		busyness float64
		patience time.Duration
		said     string
	}{
		{0, time.Minute, "waited 1m0s in vain: it"},
		{0.8, time.Minute, "waited 1m0s in vain: it"},
		{2.5, 150 * time.Second, "waited 2m30s in vain: it. The computer has 2 times the work that it can do, so run this test alone"},
		{40, 5 * time.Minute, "waited 5m0s in vain: it. The computer has 40 times the work that it can do, so run this test alone"},
	} {
		patience := patienceAt(test.busyness)
		if said := inVain(patience, ": it", test.busyness); patience != test.patience || said != test.said {
			t.Errorf("at %v: %s and %q, want %s and %q", test.busyness, patience, said, test.patience, test.said)
		}
	}
}
