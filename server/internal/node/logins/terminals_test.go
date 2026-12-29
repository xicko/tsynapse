package logins

import (
	"bytes"
	"encoding/binary"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	bootedMark    = 2
	closedMark    = 8
	signatureMark = 10
	entrySize     = 628
)

func entryOf(kind int16, user, line, host string, at time.Time) []byte {
	entry := terminalEntry{Process: leader, Kind: kind, Seconds: int32(at.Unix()), Micros: int32(at.Nanosecond() / 1000)}
	copy(entry.User[:], user)
	copy(entry.Line[:], line)
	copy(entry.Host[:], host)
	var written bytes.Buffer
	_ = binary.Write(&written, binary.LittleEndian, entry)
	return written.Bytes()
}

func terminalFile(t *testing.T, entries ...[]byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "utmpx")
	if err := os.WriteFile(file, bytes.Join(entries, nil), 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func change(t *testing.T, file string, place int, entry []byte) {
	t.Helper()
	opened, err := os.OpenFile(file, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := opened.WriteAt(entry, int64(place*entrySize)); err != nil {
		t.Fatal(err)
	}
	if err := opened.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestATerminalFromAnotherComputerIsSeen(t *testing.T) {
	t.Parallel()
	at := time.Date(2026, 5, 4, 12, 0, 0, 123000, time.UTC)
	signature := entryOf(signatureMark, terminalsSignature, "", "", time.Unix(0, 0))
	if len(signature) != entrySize {
		t.Fatalf("an entry has %d bytes, want %d", len(signature), entrySize)
	}
	file := terminalFile(
		t,
		signature,
		entryOf(bootedMark, "", "", "", at),
		entryOf(openTerminal, "somebody", "console", "", at),
		entryOf(openTerminal, "somebody", "ttys001", "100.64.0.1", at),
		entryOf(closedMark, "somebody", "ttys002", "100.64.0.2", at),
		entryOf(openTerminal, "somebody", "ttys003", "a-name", at),
	)
	told, ended, began := make(chan session, 10), make(chan error, 1), make(chan struct{})
	go func() {
		ended <- (&terminals{file: file}).watch(t.Context(), func() { close(began) }, func(seen session) { told <- seen })
	}()
	want := func(address string, at time.Time) {
		t.Helper()
		login := nodelink.Login{Service: nodelink.LoginSSH, Address: netip.MustParseAddr(address), At: at}
		if got := until.Received(t, told); got != (session{login: login, process: leader}) {
			t.Fatalf("saw %+v, want %+v", got, login)
		}
	}
	until.Received(t, began)
	want("100.64.0.1", at)

	change(t, file, 6, entryOf(openTerminal, "somebody", "ttys004", "fe80::1%en0", at.Add(time.Minute)))
	want("fe80::1", at.Add(time.Minute))
	change(t, file, 3, entryOf(closedMark, "somebody", "ttys001", "", at.Add(time.Minute)))
	change(t, file, 3, entryOf(openTerminal, "somebody", "ttys001", "100.64.0.1", at.Add(time.Hour)))
	want("100.64.0.1", at.Add(time.Hour))

	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	if err := until.Received(t, ended); !errors.Is(err, errTerminalsGone) {
		t.Errorf("the watch ended with %v", err)
	}
}

func TestAFileOfAnotherFormIsNoListOfTerminals(t *testing.T) {
	t.Parallel()
	for name, file := range map[string]string{
		"empty":   terminalFile(t),
		"another": terminalFile(t, entryOf(openTerminal, "somebody", "ttys001", "100.64.0.1", time.Unix(1, 0))),
		"missing": filepath.Join(t.TempDir(), "utmpx"),
	} {
		err := (&terminals{file: file}).watch(t.Context(), func() { t.Errorf("%s: it claims to see logins", name) }, func(seen session) { t.Errorf("%s: saw %+v", name, seen) })
		if err == nil {
			t.Errorf("%s: nothing is wrong with it", name)
		}
	}
}
