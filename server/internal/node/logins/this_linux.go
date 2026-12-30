package logins

import (
	"context"
	"os/exec"

	"github.com/godbus/dbus/v5"

	"github.com/xicko/tsynapse/server/internal/printed"
)

func thisComputer() ([]sessions, reader) {
	dial := func(ctx context.Context) (*dbus.Conn, error) { return dbus.ConnectSystemBus(dbus.WithContext(ctx)) }
	return []sessions{&logind{dial: dial}}, readJournal
}

func readJournal(ctx context.Context, arguments []string, each func(line []byte)) error {
	command := exec.CommandContext(ctx, "journalctl")
	command.Args = append(command.Args, arguments...)
	return printed.EachLine(ctx, command, each)
}
