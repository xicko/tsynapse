//go:build darwin || linux

package terminal

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (o *terminal) fillWindow() {
	o.t.Helper()
	for frames := 0; frames < nodelink.TerminalOutputAhead; {
		output := o.receive()
		o.shown.Write(output.Data)
		if len(output.Data) > 0 {
			frames++
		}
	}
}

func TestAReaderThatStandsStillHoldsAProgramWithoutTmuxBack(t *testing.T) {
	t.Parallel()
	progress := filepath.Join(t.TempDir(), "progress")
	opened := linkTo(t, newExecutor(t).Handlers(nil)).keep(t, fmt.Sprintf(
		`read line; awk 'BEGIN { for (i = 1; ; i++) { print i; if (i %% 5000 == 0) { print i > "%s"; fflush() } } }'`, progress))
	opened.look(true)
	opened.enter("")
	opened.fillWindow()
	printed := func() int64 {
		written, err := os.Stat(progress)
		if errors.Is(err, fs.ErrNotExist) {
			return 0
		}
		if err != nil {
			t.Fatal(err)
		}
		return written.Size()
	}
	stopped := false
	for deadline := time.Now().Add(patience); !stopped && time.Now().Before(deadline); {
		before := printed()
		time.Sleep(time.Second)
		stopped = printed() == before
	}
	if !stopped {
		t.Fatal("the program goes on printing although nobody reads it")
	}
	held := printed()
	opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalOutputAhead})
	for deadline := time.Now().Add(patience); printed() == held; opened.show() {
		if time.Now().After(deadline) {
			t.Fatal("the program does not go on although somebody reads it")
		}
	}
}

func TestASlowReaderGetsTheEndOfAKeptProgram(t *testing.T) {
	eachWay(t, func(t *testing.T, executor *Executor) {
		const last = 300_000
		opened := linkTo(t, executor.Handlers(nil)).keep(t, fmt.Sprintf(
			`read line; awk 'BEGIN { for (i = 1; i <= %d; i++) print i }'; exit 4`, last))
		opened.look(true)
		opened.enter("")
		opened.fillWindow()
		_, inTime, _ := strings.Cut(opened.shown.String(), "1\r\n")
		opened.send(nodelink.TerminalInput{Acknowledged: nodelink.TerminalOutputAhead})
		if exitCode, err := opened.finish(); err != nil || exitCode != 4 {
			t.Fatalf("exit code = %d, %v, want 4", exitCode, err)
		}
		var want strings.Builder
		for line := range last {
			fmt.Fprintf(&want, "%d\r\n", line+1)
		}
		_, got, _ := strings.Cut(strings.ReplaceAll(opened.shown.String(), "\r\r\n", "\r\n"), "1\r\n")
		wantAll(t, executor, "1\r\n"+got, want.String(), len(inTime), last)
	})
}
