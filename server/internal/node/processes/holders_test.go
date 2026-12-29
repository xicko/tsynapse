//go:build darwin || linux

package processes

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"syscall"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"
)

func listenIn(t *testing.T, mark string, work ...string) (port uint16) {
	t.Helper()
	command := helper(work...)
	command.Env = append(command.Env, Mark(mark))
	command.Stdout = nil
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	var id int
	if _, err := fmt.Fscanln(bufio.NewReader(output), &id, &port); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = syscall.Kill(id, syscall.SIGKILL)
		_ = command.Wait()
	})
	return port
}

func TestAPortIsNamedByTheProgramOfSomebodyElse(t *testing.T) {
	t.Parallel()
	skipInsideOfAService(t)
	foreign, ours, ofAnAgent := listenIn(t, "", "leave", "listen"), listenIn(t, "", "listen"), listenIn(t, uniqueMark(t), "leave", "listen")
	program, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	var held []Holder
	want := Holder{Port: foreign, Program: filepath.Base(program)}
	until.True(t, "the program that was left alone is named", func() bool {
		held, err = (&Holders{}).Below(t.Context(), math.MaxUint16)
		return err == nil && slices.Contains(held, want)
	})
	if slices.ContainsFunc(held, func(one Holder) bool { return one.Port == ours }) {
		t.Error("what this program started itself is named, too")
	}
	if slices.ContainsFunc(held, func(one Holder) bool { return one.Port == ofAnAgent }) {
		t.Error("the server of an agent is named, too")
	}
}
