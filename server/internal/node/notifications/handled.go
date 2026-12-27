package notifications

import (
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"time"
)

const handledName = "handled-until.txt"

type handled struct {
	folder func() (string, error)
	now    func() time.Time
	logger *slog.Logger

	until   time.Time
	refuses bool
}

func (h *handled) begin() {
	if !h.until.IsZero() {
		return
	}
	until, err := h.load()
	if err != nil {
		h.logger.Warn("what this computer showed while the app was closed is not sent", "error", err)
	}
	if h.until = until; until.IsZero() {
		h.moveTo(h.now())
	}
}

func (h *handled) forward(post func(posted)) func(posted) {
	return func(received posted) {
		if received.earlier && !h.isMissing(received.at) {
			return
		}
		post(received)
		h.moveTo(received.at)
	}
}

func (h *handled) isMissing(at time.Time) bool {
	return at.After(h.until) && !at.After(h.now())
}

func (h *handled) moveTo(at time.Time) {
	if now := h.now(); at.After(now) {
		at = now
	}
	if !at.After(h.until) {
		return
	}
	h.until = at
	err := h.save()
	if err != nil && !h.refuses {
		h.logger.Warn("notifications can be sent a second time after the next start", "error", err)
	}
	h.refuses = err != nil
}

func (h *handled) load() (time.Time, error) {
	folder, err := h.folder()
	if err != nil {
		return time.Time{}, err
	}
	content, err := os.ReadFile(filepath.Join(filepath.Clean(folder), handledName))
	if errors.Is(err, fs.ErrNotExist) {
		return time.Time{}, nil
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("read which notifications were handled: %w", err)
	}
	until, err := time.Parse(time.RFC3339Nano, string(content))
	if err != nil {
		return time.Time{}, fmt.Errorf("read which notifications were handled: %w", err)
	}
	return until, nil
}

func (h *handled) save() error {
	folder, err := h.folder()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return fmt.Errorf("remember which notifications were handled: %w", err)
	}
	path := filepath.Join(folder, handledName)
	unfinished := path + ".new"
	if err := os.WriteFile(unfinished, []byte(h.until.UTC().Format(time.RFC3339Nano)), 0o600); err != nil {
		return fmt.Errorf("remember which notifications were handled: %w", err)
	}
	if err := os.Rename(unfinished, path); err != nil {
		return fmt.Errorf("remember which notifications were handled: %w", err)
	}
	return nil
}

func forgetHandled(folder string) error {
	if err := os.Remove(filepath.Join(folder, handledName)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("forget which notifications were handled: %w", err)
	}
	return nil
}
