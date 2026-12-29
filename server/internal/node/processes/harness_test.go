//go:build darwin || linux

package processes

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const workVariable = "PROCESSES_TEST_WORK"

func TestMain(m *testing.M) {
	if work := os.Getenv(workVariable); work != "" {
		perform(strings.Fields(work))
		return
	}
	os.Exit(m.Run())
}

func perform(work []string) {
	switch work[0] {
	case "burn":
		length, err := time.ParseDuration(work[1])
		must(err)
		burn(length)
		say("burnt")
		if len(work) > 2 {
			forever()
		}
	case "together":
		for _, part := range work[1:] {
			must(helper(strings.Split(part, ",")...).Run())
		}
		say("together")
		forever()
	case "leave":
		left := helper(strings.Split(work[1], ",")...)
		left.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		must(left.Start())
	case "abandon":
		must(helper("part").Run())
		say("abandoned")
		forever()
	case "part":
		left := helper("wait")
		left.Stdout = nil
		left.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
		must(left.Start())
	case "wait":
		say("waits")
		forever()
	case "listen":
		listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:0")
		must(err)
		fmt.Println(os.Getpid(), listener.Addr().(*net.TCPAddr).Port)
		forever()
	case "ignore":
		signal.Ignore(syscall.SIGTERM)
		say("ignores")
		forever()
	}
}

func uniqueMark(t *testing.T) string { return fmt.Sprintf("%s-%d", t.Name(), os.Getpid()) }

func forever() {
	for {
		<-time.After(time.Hour)
	}
}

func say(word string) {
	fmt.Println(word, own().Milliseconds())
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func own() time.Duration {
	var used syscall.Rusage
	must(syscall.Getrusage(syscall.RUSAGE_SELF, &used))
	return time.Duration(used.Utime.Nano() + used.Stime.Nano())
}

func burn(length time.Duration) {
	for own() < length {
		for count := range 10_000 {
			_ = strconv.Itoa(count)
		}
	}
}

func helper(work ...string) *exec.Cmd {
	program, err := os.Executable()
	must(err)
	command := exec.CommandContext(context.Background(), program)
	command.Env = append(os.Environ(), workVariable+"="+strings.Join(work, " "))
	command.Stdout, command.Stderr = os.Stdout, os.Stderr
	return command
}

type followed struct {
	command *exec.Cmd
	tree    *Tree
	told    *bufio.Scanner
	id      int
}

func follow(t *testing.T, work ...string) *followed {
	t.Helper()
	command := helper(work...)
	command.Env = append(command.Env, Mark(uniqueMark(t)))
	command.Stdout = nil
	output, err := command.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	Prepare(command)
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	tree, err := Follow(command, uniqueMark(t), func(map[int]int64) {})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		tree.Kill()
		_ = command.Wait()
		tree.Close()
	})
	return &followed{command: command, tree: tree, told: bufio.NewScanner(output), id: command.Process.Pid}
}

func (f *followed) hears(t *testing.T, word string) (spent time.Duration) {
	t.Helper()
	if !f.told.Scan() {
		t.Fatalf("the process ended before it said %q", word)
	}
	said, milliseconds, _ := strings.Cut(f.told.Text(), " ")
	count, err := strconv.Atoi(milliseconds)
	if said != word || err != nil {
		t.Fatalf("the process said %q, want %q", f.told.Text(), word)
	}
	return time.Duration(count) * time.Millisecond
}

func (f *followed) measure(t *testing.T) Use {
	t.Helper()
	seen, err := Look()
	if err != nil {
		t.Fatal(err)
	}
	return f.tree.Measure(seen)
}
