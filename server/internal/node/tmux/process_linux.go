package tmux

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const foregroundField = 5

func foreground(shell int) process {
	details, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(shell), "stat"))
	if err != nil {
		return process{}
	}
	group := foregroundGroup(details)
	if group <= 0 {
		return process{}
	}
	folder := filepath.Join("/proc", strconv.Itoa(group))
	path, _ := os.Readlink(filepath.Join(folder, "exe"))
	arguments, _ := os.ReadFile(filepath.Join(folder, "cmdline"))
	return process{path: path, arguments: strings.Split(strings.TrimRight(string(arguments), "\x00"), "\x00")}
}

func foregroundGroup(details []byte) int {
	name := bytes.LastIndexByte(details, ')')
	if name < 0 {
		return 0
	}
	fields := bytes.Fields(details[name+1:])
	if len(fields) <= foregroundField {
		return 0
	}
	group, err := strconv.Atoi(string(fields[foregroundField]))
	if err != nil {
		return 0
	}
	return group
}
