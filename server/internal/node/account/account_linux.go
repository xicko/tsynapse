package account

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"strings"

	"github.com/xicko/tsynapse/server/internal/printed"
)

const shellField = 6

func Shell(ctx context.Context) string {
	lookup := exec.CommandContext(ctx, "getent", "passwd")
	lookup.Args = append(lookup.Args, strconv.Itoa(os.Getuid()))
	answer, err := printed.Answer(lookup)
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
