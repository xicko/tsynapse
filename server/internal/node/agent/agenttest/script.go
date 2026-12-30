//go:build darwin || linux

package agenttest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

type actor interface {
	say(text string)
	tell(text string)
	use(tool string, input json.RawMessage)
	await() string
	fail(reason string)
	isInterrupted() bool
	hasFailed() bool
	crew() (crewClient, bool)
}

type backgroundWorker interface {
	background()
}

type interruptible interface {
	interrupt(command string)
}

type inventor interface {
	invent(kind string)
}

var defiant atomic.Bool

func perform(actor actor, script string) {
	for line := range strings.Lines(script) {
		if actor.isInterrupted() {
			return
		}
		verb, rest, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "> ")), " ")
		switch verb {
		case "say":
			actor.say(rest)
		case "use":
			tool, input, _ := strings.Cut(rest, " ")
			actor.use(tool, json.RawMessage(input))
		case "requests":
			requestThrough(actor, rest)
		case "together":
			together(actor, rest)
		case "await":
			perform(actor, actor.await())
		case "open":
			openListed(actor, script)
		case "ask", "plan":
			_, after, _ := strings.Cut(script, line)
			consult(actor, verb, rest, after)
			if verb == "plan" {
				return
			}
		case "fail":
			actor.fail(rest)
			return
		case "limit":
			reachLimit(actor, rest)
			if actor.hasFailed() {
				return
			}
		case "overload":
			overload(actor)
			if actor.hasFailed() {
				return
			}
		case "background":
			working, able := actor.(backgroundWorker)
			if !able {
				must(errors.New("this agent has no background work"))
			}
			working.background()
		case "timer":
			setTimer(actor, rest)
		case "fires":
			fire(actor, rest)
		case "wakes":
			wake(actor, rest)
		case "interrupt":
			stopped, able := actor.(interruptible)
			if !able {
				must(errors.New("this agent has no turns to interrupt"))
			}
			stopped.interrupt(rest)
			return
		case "run":
			runCommand(rest)
		case "serve":
			serve(actor, rest)
		case "crash":
			fmt.Fprintln(os.Stderr, rest)
			os.Exit(3)
		case "children":
			startChildren()
		case "escape":
			startEscaped()
		case "stubborn":
			signal.Ignore(syscall.SIGTERM)
		case "defy":
			defiant.Store(true)
		case "hang":
			for defiant.Load() || !actor.isInterrupted() {
				time.Sleep(pause)
			}
		case "settings", "spend", "stiff", compactPrompt:
			steer(actor, verb, rest)
		case "reach":
			pursue(actor, rest)
		case "Continue":
			_, goal, _ := strings.Cut(rest, ": ")
			perform(actor, goal)
		case "tasks":
			listTasks(actor, json.RawMessage(rest))
		case "servers":
			reciteServers(actor)
		case "skills":
			reciteSkills(actor)
		case "recall":
			recall(actor)
		case "crew":
			useCrew(actor, rest)
		case "delegate":
			delegate(actor)
		case "switch", "helper":
			replace(actor, verb, rest)
		case "think", "write", "print", "clock", "abandon":
			dictate(actor, verb, rest)
		case "flood":
			count, err := strconv.Atoi(rest)
			must(err)
			for number := range count {
				actor.tell("message " + strconv.Itoa(number+1))
			}
		case "emits":
			inventive, able := actor.(inventor)
			if !able {
				must(errors.New("this agent has no messages of its own"))
			}
			inventive.invent(rest)
		case "title":
		case "suggest":
			if claude, isClaude := actor.(*fakeClaude); isClaude {
				claude.suggested = rest
			}
		case "variables":
			actor.say(strings.Join(variableNames(), " "))
		case "arguments":
			actor.say(strings.Join(os.Args[1:], "\n"))
		case "given":
			codex, isCodex := actor.(*fakeCodex)
			if !isCodex {
				actor.say("only codex gets its settings this way")
				continue
			}
			given, err := json.Marshal(codex.given)
			must(err)
			actor.say(string(given))
		case "folder":
			folder, err := os.Getwd()
			must(err)
			actor.say(folder)
		}
	}
}

func together(actor actor, tools string) {
	var group sync.WaitGroup
	for tool := range strings.FieldsSeq(tools) {
		group.Go(func() { actor.use(tool, json.RawMessage(`{"command":"run `+tool+`"}`)) })
	}
	group.Wait()
}

func variableNames() []string {
	var names []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func startChildren() {
	ctx := context.Background()
	near := exec.CommandContext(ctx, "/bin/sleep", "600")
	must(near.Start())
	ownGroup := exec.CommandContext(ctx, "/bin/sleep", "601")
	ownGroup.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	must(ownGroup.Start())
	orphanMaker := exec.CommandContext(ctx, "/bin/sh", "-c", "/bin/sleep 602 >/dev/null 2>&1 & echo $!")
	orphanMaker.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	orphan, err := orphanMaker.Output()
	must(err)
	recordChildren(fmt.Sprintf("%d %d %s", near.Process.Pid, ownGroup.Process.Pid, orphan))
}

func recordChildren(recorded string) {
	must(os.WriteFile(childrenFile+".new", []byte(recorded), 0o600))
	must(os.Rename(childrenFile+".new", childrenFile))
}

func startEscaped() {
	shell := exec.CommandContext(context.Background(), "/bin/sh", "-c", "/bin/sleep 603 >/dev/null 2>&1 & echo $!; read -r line")
	shell.Env = []string{}
	shell.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	input, err := shell.StdinPipe()
	must(err)
	output, err := shell.StdoutPipe()
	must(err)
	must(shell.Start())
	escaped, err := bufio.NewReader(output).ReadString('\n')
	must(err)
	recordChildren(escaped)
	awaitSignal(abandonFile)
	_, err = input.Write([]byte("\n"))
	must(err)
	must(shell.Wait())
	must(os.WriteFile(abandonedFile, nil, 0o600))
}

func awaitSignal(signal string) {
	for !isThere(signal) {
		time.Sleep(pause)
	}
}

func isThere(signal string) bool {
	_, err := os.Stat(signal)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		must(err)
	}
	return err == nil
}

func recordUse(tool string) {
	must(os.WriteFile(filepath.Base(tool)+".used", nil, 0o600))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "fake agent:", err)
		os.Exit(4)
	}
}
