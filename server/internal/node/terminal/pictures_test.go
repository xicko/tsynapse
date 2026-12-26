//go:build darwin || linux

package terminal

import (
	"bytes"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const pngStart = "\x89PNG\r\n\x1a\n"

func (l *link) sendPicture(t *testing.T, content []byte) (string, error) {
	t.Helper()
	stream, err := l.hub.Open(t.Context(), nodelink.MethodTerminalPicture, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	if err := nodelink.SendBuild(t.Context(), stream, bytes.NewReader(content), int64(len(content))); err != nil {
		return "", err
	}
	var kept nodelink.TerminalPictureKept
	err = stream.Result(t.Context(), &kept)
	return kept.Text, err
}

func linkWithPictures(t *testing.T) (linked *link, folder string) {
	t.Helper()
	folder = filepath.Join(t.TempDir(), "pasted")
	executor := New(config.Node{}, slog.New(slog.DiscardHandler))
	executor.pictures = func() (string, error) { return folder, nil }
	return linkTo(t, executor.Handlers(nil)), folder
}

func TestAPastedPictureIsKeptForADayAndNamed(t *testing.T) {
	t.Parallel()
	linked, folder := linkWithPictures(t)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for name, age := range map[string]time.Duration{"picture-old.png": 25 * time.Hour, "picture-new.png": time.Hour, "mine.png": 90 * time.Hour} {
		path := filepath.Join(folder, name)
		if err := errors.Join(os.WriteFile(path, nil, 0o600), os.Chtimes(path, now, now.Add(-age))); err != nil {
			t.Fatal(err)
		}
	}
	picture := append([]byte(pngStart), bytes.Repeat([]byte("pixels"), 200_000)...)
	path, err := linked.sendPicture(t, picture)
	if err != nil {
		t.Fatal(err)
	}
	stored, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(stored, picture) || filepath.Dir(path) != folder || filepath.Ext(path) != ".png" {
		t.Fatalf("%s has %d bytes, %v", path, len(stored), err)
	}
	if about, err := os.Stat(path); err != nil || about.Mode().Perm() != 0o600 {
		t.Fatalf("others can read the picture: %v, %v", about.Mode(), err)
	}
	for name, stays := range map[string]bool{"picture-old.png": false, "picture-new.png": true, "mine.png": true} {
		if _, err := os.Stat(filepath.Join(folder, name)); (err == nil) != stays {
			t.Errorf("%s: %v, stays should be %t", name, err, stays)
		}
	}
}

func TestOnlyAPictureIsKept(t *testing.T) {
	t.Parallel()
	linked, folder := linkWithPictures(t)
	for name, content := range map[string][]byte{
		"a script":  []byte("#!/bin/sh\necho hello"),
		"a page":    []byte("<html><script>alert(1)</script></html>"),
		"too large": append([]byte(pngStart), make([]byte, nodelink.PictureLimit)...),
	} {
		if path, err := linked.sendPicture(t, content); !nodelink.HasCode(err, nodelink.CodeInvalid) {
			t.Errorf("%s became %q, %v", name, path, err)
		}
	}
	if entries, err := os.ReadDir(folder); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the folder has %v, %v", entries, err)
	}
}

func TestAPathIsQuotedForItsShell(t *testing.T) {
	t.Parallel()
	for _, test := range []struct{ path, system, want string }{
		{"/home/me/.cache/picture-1.png", "linux", "/home/me/.cache/picture-1.png"},
		{"/Users/me too/picture-1.png", "darwin", "'/Users/me too/picture-1.png'"},
		{"/home/o'me; rm/picture-1.png", "linux", `'/home/o'\''me; rm/picture-1.png'`},
		{`C:\Users\me too\picture-1.png`, "windows", `"C:\Users\me too\picture-1.png"`},
	} {
		if got := quoted(test.path, test.system); got != test.want {
			t.Errorf("%s on %s is %s, want %s", test.path, test.system, got, test.want)
		}
	}
}
