package terminal

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestATerminalIsInUseUntilItIsForgottenOrClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor := &Executor{}
		if executor.Busy() != "" {
			t.Fatal("a computer without a terminal is busy")
		}
		closeFirst := executor.usage.open()
		closeSecond := executor.usage.open()
		time.Sleep(forgottenAfter - time.Second)
		if executor.Busy() == "" {
			t.Fatal("an open terminal is not in use")
		}
		executor.usage.mark()
		time.Sleep(forgottenAfter - time.Second)
		if executor.Busy() == "" {
			t.Fatal("a used terminal is not in use")
		}
		time.Sleep(time.Second)
		if executor.Busy() != "" {
			t.Fatal("a forgotten terminal is in use")
		}
		executor.usage.mark()
		closeFirst()
		if executor.Busy() == "" {
			t.Fatal("closing one terminal closed both")
		}
		closeSecond()
		if executor.Busy() != "" {
			t.Fatal("a closed terminal is in use")
		}
	})
}
