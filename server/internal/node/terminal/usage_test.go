package terminal

import (
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

func TestATerminalIsInUseUntilItIsForgottenOrClosed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		executor := New(config.Node{}, slog.New(slog.DiscardHandler))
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
		if executor.Holds() == "" {
			t.Fatal("an update would end a forgotten terminal")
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
		if executor.Holds() != "" {
			t.Fatal("a closed terminal holds an update")
		}
	})
}
