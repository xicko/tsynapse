//go:build darwin || linux

package heavy

import (
	"bufio"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

type started struct {
	holder *exec.Cmd
	queue  *Queue
	id     int
}

func startHeavy(t *testing.T, sessionID string) started {
	t.Helper()
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	state := t.TempDir()
	holder := exec.CommandContext(context.WithoutCancel(t.Context()), program, state, sessionID, "/bin/sh", "-c", "echo $$; exec sleep 600")
	holder.Env = append(os.Environ(), actVariable+"=run")
	output, err := holder.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := holder.Start(); err != nil {
		t.Fatal(err)
	}
	line, err := bufio.NewReader(output).ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	id, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(id, syscall.SIGKILL)
		_ = holder.Process.Kill()
		_ = holder.Wait()
	})
	queue := In(state, 1)
	queue.lookAgain = 5 * time.Millisecond
	until.True(t, "the queue knows the command", func() bool {
		works, err := queue.List()
		return err == nil && len(works) == 1 && works[0].Program.ID == id
	})
	return started{holder: holder, queue: queue, id: id}
}

func (s started) isFree(t *testing.T) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	turn, err := s.queue.Wait(ctx, Work{Command: "next"}, unheard)
	if err != nil {
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatal(err)
		}
		return false
	}
	if err := turn.End(); err != nil {
		t.Error(err)
	}
	return true
}

func TestAPlaceIsTakenWhileItsCommandGoesOnAlone(t *testing.T) {
	t.Parallel()
	running := startHeavy(t, "a")
	_ = running.holder.Process.Kill()
	_ = running.holder.Wait()
	if running.isFree(t) {
		t.Error("a second command began beside one that lost its queue")
	}
	if err := syscall.Kill(running.id, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	until.True(t, "the place is free", func() bool { return running.isFree(t) })
}

func TestACommandThatSomebodyPausedHoldsNobodyUp(t *testing.T) {
	t.Parallel()
	byHand, byAnAgent := startHeavy(t, ""), startHeavy(t, "a")
	for _, one := range []started{byHand, byAnAgent} {
		for _, id := range []int{one.id, one.holder.Process.Pid} {
			if err := syscall.Kill(id, syscall.SIGSTOP); err != nil {
				t.Fatal(err)
			}
		}
	}
	until.True(t, "the place of a paused command is free", func() bool { return byHand.isFree(t) })
	if byAnAgent.isFree(t) {
		t.Error("the limit for agents pauses them for moments, and a second command began")
	}
	if err := syscall.Kill(byHand.id, syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	if err := byHand.holder.Process.Signal(syscall.SIGCONT); err != nil {
		t.Fatal(err)
	}
	until.True(t, "a command that goes on has its place again", func() bool { return !byHand.isFree(t) })
}

func TestACommandIsNamedByItsRepository(t *testing.T) {
	t.Parallel()
	top := filepath.Join(t.TempDir(), "shop")
	inside := filepath.Join(top, "apps", "mobile")
	if err := os.MkdirAll(inside, 0o700); err != nil {
		t.Fatal(err)
	}
	if name := projectOf(inside); name != "mobile" {
		t.Errorf("without a repository it is %q", name)
	}
	if err := os.WriteFile(filepath.Join(top, repository), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if name := projectOf(inside); name != "shop" {
		t.Errorf("in a repository it is %q", name)
	}
}
