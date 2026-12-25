package tmux

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	stateField      = 0
	foregroundField = 5
)

func hasEnded(process int) bool {
	details, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(process), "stat"))
	if err != nil {
		return errors.Is(err, fs.ErrNotExist)
	}
	state := fieldIn(details, stateField)
	return state == "Z" || state == "X"
}

func ForegroundGroup(shell int) int {
	details, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(shell), "stat"))
	if err != nil {
		return 0
	}
	return foregroundGroup(details)
}

func foreground(shell int) process {
	group := ForegroundGroup(shell)
	if group <= 0 {
		return process{}
	}
	folder := filepath.Join("/proc", strconv.Itoa(group))
	path, _ := os.Readlink(filepath.Join(folder, "exe"))
	arguments, _ := os.ReadFile(filepath.Join(folder, "cmdline"))
	return process{path: path, arguments: strings.Split(strings.TrimRight(string(arguments), "\x00"), "\x00")}
}

func foregroundGroup(details []byte) int {
	group, err := strconv.Atoi(fieldIn(details, foregroundField))
	if err != nil {
		return 0
	}
	return group
}

func fieldIn(details []byte, place int) string {
	name := bytes.LastIndexByte(details, ')')
	if name < 0 {
		return ""
	}
	fields := bytes.Fields(details[name+1:])
	if len(fields) <= place {
		return ""
	}
	return string(fields[place])
}
