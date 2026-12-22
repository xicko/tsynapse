package terminal

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"
)

const shellField = 6

func accountShell(ctx context.Context) string {
	lookup := exec.CommandContext(ctx, "getent", "passwd")
	lookup.Args = append(lookup.Args, strconv.Itoa(os.Getuid()))
	answer, err := lookup.Output()
	if err != nil {
		return ""
	}
	return shellFrom(string(answer))
}

func shellFrom(entry string) string {
	fields := strings.Split(strings.TrimSpace(entry), ":")
	if len(fields) <= shellField {
		return ""
	}
	return fields[shellField]
}
