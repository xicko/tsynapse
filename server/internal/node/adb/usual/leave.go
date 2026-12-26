package usual

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"tailscale.com/net/tsaddr"

	"github.com/xicko/tsynapse/server/internal/node/adb/ownserver"
)

const (
	noteFile   = "usual-adb-server.json"
	folderMode = 0o700
	noteMode   = 0o600

	patience = 10 * time.Second

	connectsByItself = "._adb-tls-connect._tcp"
)

type note struct {
	IsOver  bool     `json:"isOver,omitempty"`
	Program *program `json:"program,omitempty"`
}

type Leaving struct {
	server Server
	folder string
	isOver bool
}

func NewLeaving(server Server, folder string) *Leaving {
	return &Leaving{server: server, folder: folder, isOver: folder == ""}
}

func (l *Leaving) IsOver() bool { return l.isOver }

func (l *Leaving) GoOn(ctx context.Context) error {
	if l.isOver {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	left, err := l.read()
	if err != nil {
		return err
	}
	if left.IsOver {
		l.isOver = true
		return nil
	}
	if left.Program == nil {
		if left, err = l.takePhonesOut(ctx); err != nil {
			return err
		}
	}
	if !left.IsOver {
		if left.IsOver, err = l.endUnused(ctx, *left.Program); err != nil || !left.IsOver {
			return err
		}
	}
	if err := l.write(note{IsOver: true}); err != nil {
		return err
	}
	l.isOver = true
	return nil
}

func (l *Leaving) takePhonesOut(ctx context.Context) (note, error) {
	isThere := l.server.isThere(ctx)
	if ctx.Err() != nil {
		return note{}, ctx.Err()
	}
	if !isThere {
		return note{IsOver: true}, nil
	}
	phones, err := l.ask(ctx, "host:devices")
	if errors.Is(err, ownserver.ErrRefused) {
		return note{IsOver: true}, nil
	}
	if err != nil {
		return note{}, err
	}
	for _, serial := range serialsIn(phones) {
		if at, err := netip.ParseAddrPort(serial); err != nil || !tsaddr.IsTailscaleIP(at.Addr()) {
			continue
		}
		if _, err := l.ask(ctx, "host:disconnect:"+serial); err != nil && !errors.Is(err, ownserver.ErrRefused) {
			return note{}, err
		}
	}
	found, _, isFound, err := l.server.ownProgram(ctx)
	if err != nil {
		return note{}, err
	}
	if !isFound {
		return note{IsOver: true}, nil
	}
	left := note{Program: &found}
	return left, l.write(left)
}

func (l *Leaving) endUnused(ctx context.Context, before program) (isOver bool, err error) {
	now, clients, isFound, err := l.server.ownProgram(ctx)
	if err != nil {
		return false, err
	}
	if !isFound || !now.isSameAs(before) {
		return true, nil
	}
	if clients > 0 {
		return false, nil
	}
	devices, err := l.ask(ctx, "host:devices")
	if err != nil {
		return false, err
	}
	forwards, err := l.ask(ctx, "host:list-forward")
	if err != nil {
		return false, err
	}
	isChosen := func(serial string) bool { return !strings.HasSuffix(serial, connectsByItself) }
	if forwards != "" || slices.ContainsFunc(serialsIn(devices), isChosen) {
		return false, nil
	}
	connection, err := ownserver.Send(ctx, l.server, "host:kill")
	if err != nil {
		return false, err
	}
	return true, connection.Close()
}

func (l *Leaving) ask(ctx context.Context, service string) (string, error) {
	connection, err := ownserver.Send(ctx, l.server, service)
	if err != nil {
		return "", err
	}
	defer func() { _ = connection.Close() }()
	defer ownserver.CloseWith(ctx, connection)()
	return ownserver.ReadAnswer(connection)
}

func serialsIn(devices string) []string {
	var serials []string
	for line := range strings.Lines(devices) {
		if end := strings.LastIndexByte(line, '\t'); end > 0 {
			serials = append(serials, line[:end])
		}
	}
	return serials
}

func (l *Leaving) read() (note, error) {
	content, err := os.ReadFile(filepath.Join(l.folder, noteFile))
	if errors.Is(err, fs.ErrNotExist) {
		return note{}, nil
	}
	if err != nil {
		return note{}, err
	}
	return parseNote(content), nil
}

func parseNote(content []byte) note {
	var left note
	if json.Unmarshal(content, &left) != nil {
		return note{}
	}
	return left
}

func (l *Leaving) write(left note) error {
	content, err := json.Marshal(left)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(l.folder, folderMode); err != nil {
		return fmt.Errorf("create the settings folder: %w", err)
	}
	return os.WriteFile(filepath.Join(l.folder, noteFile), content, noteMode)
}
