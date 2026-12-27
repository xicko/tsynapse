package idle

import (
	"context"
	"fmt"
	"os"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/node/systemlibrary"
)

const (
	systemPath = "/usr/lib/libSystem.B.dylib"

	sameFile       = 1
	longestSignals = 256
)

var lockSignals = []string{"com.apple.sessionagent.screenIsLocked", "com.apple.sessionagent.screenIsUnlocked"}

func follow(ctx context.Context, changed func()) error {
	return hear(ctx, lockSignals, changed)
}

func hear(ctx context.Context, names []string, changed func()) error {
	var register func(name string, file *int32, flags int32, token *int32) uint32
	var cancel func(token int32) uint32
	if err := systemlibrary.Open(systemPath, map[string]any{"notify_register_file_descriptor": &register, "notify_cancel": &cancel}); err != nil {
		return err
	}
	var file int32
	for place, name := range names {
		var token int32
		if failed := register(name, &file, int32(min(place, sameFile)), &token); failed != 0 {
			return fmt.Errorf("follow %s: error %d", name, failed)
		}
		defer cancel(token)
	}
	own, err := unix.FcntlInt(uintptr(file), unix.F_DUPFD_CLOEXEC, 0)
	if err != nil {
		return fmt.Errorf("keep the signals of the lock: %w", err)
	}
	if err := unix.SetNonblock(own, true); err != nil {
		return fmt.Errorf("wait for the signals of the lock: %w", err)
	}
	signals := os.NewFile(uintptr(own), "lock")
	defer func() { _ = signals.Close() }()
	defer context.AfterFunc(ctx, func() { _ = signals.SetReadDeadline(time.Now()) })()
	heard := make([]byte, longestSignals)
	for {
		if _, err := signals.Read(heard); err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("hear the signals of the lock: %w", err)
		}
		changed()
	}
}
