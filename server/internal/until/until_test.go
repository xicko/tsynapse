package until

import (
	"fmt"
	"runtime"
	"testing"
	"testing/synctest"
	"time"
)

type listener struct {
	testing.TB
	heard string
}

func (l *listener) Helper() {}

func (l *listener) Fatalf(format string, values ...any) {
	l.heard = fmt.Sprintf(format, values...)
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
		isLate := func() bool { return time.Since(began) >= patience-longestPause }
		True(t, "it comes", isLate)
		if took := time.Since(began); took > patience {
			t.Fatalf("seen after %s", took)
		}
	})
}

func TestWhatNeverComesIsNamed(t *testing.T) {
	t.Parallel()
	for want, wait := range map[string]func(t testing.TB){
		"waited 1m0s in vain: the hub is ready": func(t testing.TB) {
			True(t, "the hub is ready", func() bool { return false })
		},
		"waited 1m0s in vain: the state is asleep, want awake": func(t testing.TB) {
			Equal(t, "the state", "awake", func() string { return "asleep" })
		},
	} {
		synctest.Test(t, func(t *testing.T) {
			if got := heardFrom(wait); got != want {
				t.Errorf("%q, want %q", got, want)
			}
		})
	}
}
