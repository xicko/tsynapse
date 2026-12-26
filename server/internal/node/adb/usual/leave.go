package usual

import (
	"bytes"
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
	Phones  []string `json:"phones,omitempty"`
}

type Leaving struct {
	server     Server
	ownProgram func(ctx context.Context) (found program, clients []uint32, isFound bool, err error)
	folder     string
	left       note
	written    []byte
	isKnown    bool
}

func NewLeaving(server Server, folder string) *Leaving {
	return &Leaving{server: server, ownProgram: server.ownProgram, folder: folder}
}

func (l *Leaving) GoOn(ctx context.Context, ofTheNode ...uint32) error {
	if l.folder == "" {
		return nil
	}
	if !l.isKnown {
		if err := l.read(); err != nil {
			return err
		}
	}
	var failure error
	if !l.left.IsOver {
		ctx, cancel := context.WithTimeout(ctx, patience)
		defer cancel()
		failure = l.leave(ctx, ofTheNode)
	}
	if l.left.Program == nil && !l.left.IsOver {
		return failure
	}
	return errors.Join(failure, l.write())
}

func (l *Leaving) leave(ctx context.Context, ofTheNode []uint32) error {
	found, clients, isFound, err := l.ownProgram(ctx)
	if err != nil {
		return err
	}
	if !isFound || l.left.Program != nil && !found.isSameAs(*l.left.Program) {
		l.left = note{IsOver: true}
		return nil
	}
	if l.left.Program == nil {
		devices, err := l.ask(ctx, "host:devices")
		if errors.Is(err, ownserver.ErrRefused) {
			l.left = note{IsOver: true}
			return nil
		}
		if err != nil {
			return err
		}
		l.left = note{Program: &found, Phones: slices.DeleteFunc(serialsIn(devices), isElsewhere)}
	}
	if slices.ContainsFunc(clients, func(port uint32) bool { return !slices.Contains(ofTheNode, port) }) {
		return nil
	}
	if err := l.takePhonesOut(ctx); err != nil {
		return err
	}
	return l.endUnused(ctx)
}

func (l *Leaving) takePhonesOut(ctx context.Context) error {
	for len(l.left.Phones) > 0 {
		if _, err := l.ask(ctx, "host:disconnect:"+l.left.Phones[0]); err != nil && !errors.Is(err, ownserver.ErrRefused) {
			return err
		}
		l.left.Phones = l.left.Phones[1:]
	}
	return nil
}

func (l *Leaving) endUnused(ctx context.Context) error {
	devices, err := l.ask(ctx, "host:devices")
	if err != nil {
		return err
	}
	forwards, err := l.ask(ctx, "host:list-forward")
	if err != nil {
		return err
	}
	if forwards != "" || slices.ContainsFunc(serialsIn(devices), isChosen) {
		return nil
	}
	connection, err := ownserver.Send(ctx, l.server, "host:kill")
	if err != nil {
		return err
	}
	l.left = note{IsOver: true}
	return connection.Close()
}

func isElsewhere(serial string) bool {
	at, err := netip.ParseAddrPort(serial)
	return err != nil || !tsaddr.IsTailscaleIP(at.Addr())
}

func isChosen(serial string) bool {
	return !strings.HasSuffix(strings.TrimSuffix(serial, "."), connectsByItself)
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

func (l *Leaving) read() error {
	content, err := os.ReadFile(filepath.Join(l.folder, noteFile))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if json.Unmarshal(content, &l.left) != nil {
		l.left = note{}
	}
	l.written, l.isKnown = content, true
	return nil
}

func (l *Leaving) write() error {
	content, err := json.Marshal(l.left)
	if err != nil || bytes.Equal(content, l.written) {
		return err
	}
	if err := os.MkdirAll(l.folder, folderMode); err != nil {
		return fmt.Errorf("create the settings folder: %w", err)
	}
	if err := os.WriteFile(filepath.Join(l.folder, noteFile), content, noteMode); err != nil {
		return err
	}
	l.written = content
	return nil
}
