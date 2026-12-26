package ownserver

import (
	"context"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"strings"
)

const (
	socketFile = "unix"

	noteSuffix = ".address"
	noteMode   = 0o600
)

type address struct {
	network string
	path    string
	folder  string
	note    string
}

func (a address) listening() string {
	if _, port, err := net.SplitHostPort(a.path); err == nil && a.network != socketFile {
		return "tcp:localhost:" + port
	}
	return a.reached()
}

func (a address) reached() string {
	if a.network == socketFile {
		return "localfilesystem:" + a.path
	}
	return "tcp:" + a.path
}

func (a address) Dial(ctx context.Context) (net.Conn, error) {
	return (&net.Dialer{}).DialContext(ctx, a.network, a.path)
}

func (a address) keep() error {
	if a.note == "" {
		return nil
	}
	return os.WriteFile(a.note, []byte(a.path), noteMode)
}

func (a address) tidy() {
	if a.network == socketFile {
		_ = os.Remove(a.path)
	}
	if a.folder != "" {
		_ = os.Remove(a.folder)
	}
	if a.note != "" {
		_ = os.Remove(a.note)
	}
}

func noteIn(folder, name string) string {
	if folder == "" {
		return ""
	}
	return filepath.Join(folder, name+noteSuffix)
}

func keptIn(folder, name string) (address, bool) {
	if folder == "" {
		return address{}, false
	}
	content, err := fs.ReadFile(os.DirFS(folder), name+noteSuffix)
	if err != nil {
		return address{}, false
	}
	kept, isOurs := addressAt(strings.TrimSpace(string(content)), name)
	kept.note = noteIn(folder, name)
	return kept, isOurs
}

func dismissLeftovers(ctx context.Context, folder, name string) {
	ctx, cancel := context.WithTimeout(ctx, stopPatience)
	defer cancel()
	for _, left := range leftovers(folder, name) {
		if connection, err := Send(ctx, left, "host:kill"); err == nil {
			_ = connection.Close()
		}
		left.tidy()
	}
}
