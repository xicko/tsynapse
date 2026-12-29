package ownserver

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const versionPatience = 5 * time.Second

var (
	versionLine = regexp.MustCompile(`(?m)^Version (?:\d+:)?(\d+)\.(\d+)\.(\d+)(\S*)`)

	firstWithoutUSB  = []int{29, 0, 1}
	debianWithoutUSB = "28.0.2-debian"
)

func Obeys(ctx context.Context, program string) error {
	ctx, cancel := context.WithTimeout(ctx, versionPatience)
	defer cancel()
	said, err := printed.Answer(exec.CommandContext(ctx, program, "version"))
	if err != nil {
		return fmt.Errorf("ask adb for its version: %w", err)
	}
	if !canLeaveOutUSB(string(said)) {
		return nodelink.ErrADBTooOld
	}
	return nil
}

func canLeaveOutUSB(said string) bool {
	found := versionLine.FindStringSubmatch(said)
	if found == nil {
		return false
	}
	version := make([]int, len(firstWithoutUSB))
	for index := range version {
		number, err := strconv.Atoi(found[index+1])
		if err != nil {
			return false
		}
		version[index] = number
	}
	return slices.Compare(version, firstWithoutUSB) >= 0 || found[0] == "Version "+debianWithoutUSB
}
