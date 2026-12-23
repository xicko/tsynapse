//go:build unix

package main

import (
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

const (
	roleSetting    = "TEST_TSYN_ROLE"
	programRole    = "program"
	servicesRole   = "services"
	stateSetting   = "TEST_TSYN_SERVICES"
	exitAtOnce     = "GORACE=atexit_sleep_ms=0"
	processName    = "process"
	definitionName = "definition"
)

func TestMain(m *testing.M) {
	switch os.Getenv(roleSetting) {
	case programRole:
		main()
	case servicesRole:
		os.Exit(pretendToBe(os.Args[1], os.Args[2:]))
	default:
		os.Exit(m.Run())
	}
}

func pretendToBe(manager string, arguments []string) int {
	command := strings.Join(arguments, " ")
	switch {
	case manager == "loginctl":
		return 0
	case strings.HasPrefix(command, "print gui/") && strings.Count(command, "/") == 1:
		return 0
	case strings.HasPrefix(command, "print gui/"), strings.HasPrefix(command, "--user is-active"):
		if runningNode(os.Getenv(stateSetting)) == 0 {
			return 3
		}
		return 0
	case strings.HasPrefix(command, "bootout"), strings.HasPrefix(command, "--user stop"):
		return endNode()
	case strings.HasPrefix(command, "bootstrap"):
		if runningNode(os.Getenv(stateSetting)) != 0 {
			return 5
		}
		return remember(arguments[2])
	case strings.HasPrefix(command, "--user restart"):
		endNode()
		return remember(filepath.Join(settingsFolder(), "systemd", "user", arguments[2]))
	case strings.HasPrefix(command, "kickstart -k"):
		endNode()
		return startAgain()
	default:
		return 0
	}
}

func settingsFolder() string {
	folder, err := os.UserConfigDir()
	if err != nil {
		panic(err)
	}
	return folder
}

func runningNode(state string) int {
	content, err := os.ReadFile(filepath.Join(state, processName))
	if err != nil {
		return 0
	}
	process, err := strconv.Atoi(string(content))
	if err != nil || syscall.Kill(process, 0) != nil {
		return 0
	}
	return process
}

func endNode() int {
	process := runningNode(os.Getenv(stateSetting))
	if process == 0 {
		return 0
	}
	_ = syscall.Kill(process, syscall.SIGTERM)
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if runningNode(os.Getenv(stateSetting)) == 0 {
			return 0
		}
	}
	return 1
}

func remember(definition string) int {
	content, err := os.ReadFile(definition)
	if err != nil {
		fmt.Println(err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(os.Getenv(stateSetting), definitionName), content, 0o600); err != nil {
		fmt.Println(err)
		return 1
	}
	return startAgain()
}

func startAgain() int {
	state := os.Getenv(stateSetting)
	content, err := os.ReadFile(filepath.Join(state, definitionName))
	if err != nil {
		fmt.Println(err)
		return 1
	}
	words := wordsOf(string(content))
	node := exec.CommandContext(context.Background(), words[0], words[1:]...)
	node.Env = []string{"HOME=" + os.Getenv("HOME"), "PATH=/usr/bin:/bin", roleSetting + "=" + programRole, exitAtOnce}
	node.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := node.Start(); err != nil {
		fmt.Println(err)
		return 1
	}
	if err := os.WriteFile(filepath.Join(state, processName), []byte(strconv.Itoa(node.Process.Pid)), 0o600); err != nil {
		fmt.Println(err)
		return 1
	}
	return 0
}

func wordsOf(definition string) []string {
	for line := range strings.Lines(definition) {
		if start, isStart := strings.CutPrefix(strings.TrimSpace(line), "ExecStart="); isStart {
			return strings.Split(strings.Trim(start, `"`), `" "`)
		}
	}
	var agent struct {
		Words []string `xml:"dict>array>string"`
	}
	if err := xml.Unmarshal([]byte(definition), &agent); err != nil {
		panic(err)
	}
	return slices.Clip(agent.Words)
}
