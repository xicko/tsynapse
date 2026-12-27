package agenthooks

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/tmux"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	notesName  = "agent-hooks"
	noteMode   = 0o600
	keptFor    = 7 * 24 * time.Hour
	route      = "/terminal-agents/"
	tries      = 3
	oneTry     = 10 * time.Second
	betweenTry = 5 * time.Second
	lookEvery  = 5 * time.Second
	waitsMost  = 12 * time.Hour
	nameless   = "Claude Code"
	signOfName = "✳ "
	farewell   = 5 * time.Second
)

var errAway = errors.New("the hub does not answer")

type Hub interface {
	Do(ctx context.Context, call node.Call) (*http.Response, error)
}

type Teller struct {
	Hub    Hub
	Folder string
	Here   func(ctx context.Context) (tmux.Place, bool)
	Pause  time.Duration
	Agent  func() (isThere func() bool)
}

func NewTeller(hub Hub, stateFolder string) *Teller {
	return &Teller{Hub: hub, Folder: filepath.Join(stateFolder, notesName), Here: tmux.Here, Pause: lookEvery, Agent: watchAgent}
}

type place struct {
	SessionID string `json:"sessionId"`
	WindowID  string `json:"windowId"`
}

type report struct {
	Program string `json:"program"`
	State   State  `json:"state"`
	Title   string `json:"title,omitempty"`
	Project string `json:"project,omitempty"`
	Tmux    *place `json:"tmux,omitempty"`
}

func (t *Teller) Tell(ctx context.Context, told Told) error {
	before := t.noted(told.ID)
	switch {
	case told.State == "", told.State == GoesOn && before == "", told.State == before, told.State == Done && before == Failed:
		return nil
	case told.State == GoesOn:
		return t.takeBack(ctx, told)
	}
	seen := lastChange(told.Transcript)
	if err := errors.Join(t.note(told), t.report(ctx, told)); err != nil || told.State != Waits || seen.IsZero() {
		return err
	}
	return t.untilAnswered(ctx, told, seen)
}

func (t *Teller) untilAnswered(ctx context.Context, told Told, seen time.Time) error {
	began, isThere := time.Now(), t.Agent()
	for clock.AwakeSince(began) < waitsMost && ctx.Err() == nil && isThere() {
		select {
		case <-ctx.Done():
		case <-time.After(t.Pause):
		}
		if t.noted(told.ID) != Waits {
			return nil
		}
		if !lastChange(told.Transcript).Equal(seen) {
			break
		}
	}
	told.State = GoesOn
	last, cancel := context.WithTimeout(context.WithoutCancel(ctx), farewell)
	defer cancel()
	return t.takeBack(last, told)
}

func (t *Teller) takeBack(ctx context.Context, told Told) error {
	if err := t.report(ctx, told); err != nil {
		return err
	}
	return t.forget(told.ID)
}

func lastChange(path string) time.Time {
	about, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return about.ModTime()
}

func (t *Teller) report(ctx context.Context, told Told) error {
	said := report{Program: Claude, State: told.State, Title: told.Title, Project: told.Project()}
	if here, isInTmux := t.Here(ctx); isInTmux {
		said.Tmux = &place{SessionID: here.SessionID, WindowID: here.WindowID}
		if title := titleIn(here.Title); title != "" {
			said.Title = title
		}
	}
	body, err := json.Marshal(said)
	if err != nil {
		return fmt.Errorf("write what the agent does: %w", err)
	}
	for try := 1; ; try++ {
		err := t.send(ctx, told.ID, body)
		if !errors.Is(err, errAway) || try == tries {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(betweenTry):
		}
	}
}

func titleIn(pane string) string {
	title, isNamed := strings.CutPrefix(pane, signOfName)
	title = strings.TrimSpace(title)
	if !isNamed || title == nameless || secrecy.Guess(title) != secrecy.Nothing {
		return ""
	}
	return shortened(title)
}

func (t *Teller) send(ctx context.Context, id string, body []byte) (err error) {
	ctx, cancel := context.WithTimeout(ctx, oneTry)
	defer cancel()
	response, err := t.Hub.Do(ctx, node.Call{
		Method: http.MethodPut, Path: route + id, Header: http.Header{"Content-Type": {"application/json"}}, Body: bytes.NewReader(body), Length: int64(len(body)),
	})
	if err != nil {
		return fmt.Errorf("%w: %w", errAway, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	_, _ = io.Copy(io.Discard, io.LimitReader(response.Body, mostAtOnce))
	switch {
	case response.StatusCode < http.StatusMultipleChoices:
		return nil
	case response.StatusCode >= http.StatusInternalServerError, response.StatusCode == http.StatusTooManyRequests:
		return fmt.Errorf("%w: it answered with %d", errAway, response.StatusCode)
	default:
		return fmt.Errorf("the hub answered with %d", response.StatusCode)
	}
}

func (t *Teller) noted(id string) State {
	content, err := readSmall(filepath.Join(t.Folder, id))
	if err != nil {
		return ""
	}
	return State(content)
}

func (t *Teller) note(told Told) error {
	if err := os.MkdirAll(t.Folder, folderMode); err != nil {
		return fmt.Errorf("remember what was told: %w", err)
	}
	t.tidy()
	if err := os.WriteFile(filepath.Join(t.Folder, told.ID), []byte(told.State), noteMode); err != nil {
		return fmt.Errorf("remember what was told: %w", err)
	}
	return nil
}

func (t *Teller) tidy() {
	entries, err := os.ReadDir(t.Folder)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if about, err := entry.Info(); err == nil && clock.Since(about.ModTime()) > keptFor {
			_ = os.Remove(filepath.Join(t.Folder, entry.Name()))
		}
	}
}

func (t *Teller) forget(id string) error {
	if err := os.Remove(filepath.Join(t.Folder, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("forget what was told: %w", err)
	}
	return nil
}
