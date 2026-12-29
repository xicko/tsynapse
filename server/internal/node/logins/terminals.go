package logins

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/netip"
	"os"
	"slices"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	terminalsSignature = "utmpx-1.00"
	openTerminal       = 7
	mostTerminals      = 4096
)

var (
	errTerminalsGone  = errors.New("the list of open terminals was replaced")
	errOtherTerminals = errors.New("the list of open terminals has another form")
)

type terminalEntry struct {
	User    [256]byte
	ID      [4]byte
	Line    [32]byte
	Process int32
	Kind    int16
	_       int16
	Seconds int32
	Micros  int32
	Host    [256]byte
	_       [64]byte
}

type terminals struct {
	file string
}

func (t *terminals) watch(ctx context.Context, began func(), tell func(session)) error {
	changes, err := fsnotify.NewWatcher()
	if err != nil {
		return fmt.Errorf("follow the open terminals: %w", err)
	}
	defer func() { _ = changes.Close() }()
	if err := changes.Add(t.file); err != nil {
		return fmt.Errorf("follow the open terminals: %w", err)
	}
	var known []session
	for isFirst := true; ; isFirst = false {
		open, err := t.open()
		if !isFirst && errors.Is(err, fs.ErrNotExist) {
			return errTerminalsGone
		}
		if err != nil {
			return err
		}
		if isFirst {
			began()
		}
		for _, one := range open {
			if !slices.Contains(known, one) {
				tell(one)
			}
		}
		known = open
		select {
		case <-ctx.Done():
			return ctx.Err()
		case change := <-changes.Events:
			if change.Has(fsnotify.Remove) || change.Has(fsnotify.Rename) {
				return errTerminalsGone
			}
		case err := <-changes.Errors:
			return fmt.Errorf("follow the open terminals: %w", err)
		}
	}
}

func (t *terminals) open() ([]session, error) {
	file, err := os.Open(t.file)
	if err != nil {
		return nil, fmt.Errorf("read the open terminals: %w", err)
	}
	defer func() { _ = file.Close() }()
	return remoteTerminals(file)
}

func remoteTerminals(from io.Reader) ([]session, error) {
	var first terminalEntry
	if err := binary.Read(from, binary.LittleEndian, &first); err != nil || textOf(first.User[:]) != terminalsSignature {
		return nil, errOtherTerminals
	}
	var open []session
	for range mostTerminals {
		var one terminalEntry
		err := binary.Read(from, binary.LittleEndian, &one)
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return open, nil
		}
		if err != nil {
			return nil, fmt.Errorf("read the open terminals: %w", err)
		}
		if seen, isRemote := one.session(); isRemote {
			open = append(open, seen)
		}
	}
	return open, nil
}

func (e *terminalEntry) session() (session, bool) {
	address, err := netip.ParseAddr(textOf(e.Host[:]))
	if e.Kind != openTerminal || e.Process <= 0 || err != nil {
		return session{}, false
	}
	return session{
		login: nodelink.Login{
			Service: nodelink.LoginSSH,
			Address: address.Unmap().WithZone(""),
			At:      time.Unix(int64(e.Seconds), int64(e.Micros)*int64(time.Microsecond)).UTC(),
		},
		process: uint32(e.Process),
	}, true
}

func textOf(field []byte) string {
	text, _, _ := bytes.Cut(field, []byte{0})
	return string(text)
}
