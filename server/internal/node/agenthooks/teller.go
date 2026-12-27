package agenthooks

import (
	"bytes"
	"context"
	"crypto/rand"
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

	longestPauses = 12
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
	case told.State == "", told.State == GoesOn && before.state == "", told.State == Done && (before.state == Done || before.state == Failed), told.State == Failed && before.state == Failed:
		return nil
	case told.State == GoesOn:
		return t.takeBack(ctx, told, before)
	}
	own := note{state: told.State, mark: rand.Text()}
	if err := t.write(told.ID, own); err != nil {
		return err
	}
	if told.State == Waits {
		return t.untilAnswered(ctx, told, own)
	}
	if err := t.report(ctx, told); err != nil {
		return errors.Join(err, t.forget(told.ID, own))
	}
	return nil
}

func (t *Teller) takeBack(ctx context.Context, told Told, before note) error {
	over := note{state: GoesOn, mark: before.mark}
	if err := t.write(told.ID, over); err != nil {
		return err
	}
	if err := t.report(ctx, told); err != nil {
		return err
	}
	return t.forget(told.ID, over)
}

func (t *Teller) untilAnswered(ctx context.Context, told Told, own note) error {
	began, seen, isThere := time.Now(), lastChange(told.Transcript), t.Agent()
	var heard State
	failures, again := 0, began
	for {
		current := t.noted(told.ID)
		if current.mark != own.mark {
			return nil
		}
		isLast := ctx.Err() != nil || clock.AwakeSince(began) >= waitsMost
		if current.state == Waits && (isLast || !isThere() || !lastChange(told.Transcript).Equal(seen)) {
			current.state = GoesOn
			if err := t.write(told.ID, current); err != nil {
				return err
			}
			failures, again = 0, time.Now()
		}
		if heard != current.state && (isLast || !time.Now().Before(again)) {
			err := t.tellOnce(ctx, told, current.state)
			switch {
			case err == nil && current.state == GoesOn:
				return t.forget(told.ID, current)
			case isLast, err != nil && !errors.Is(err, errAway):
				return err
			case err != nil:
				failures++
				again = time.Now().Add(t.Pause * time.Duration(min(failures, longestPauses)))
			default:
				heard, failures = current.state, 0
			}
		}
		select {
		case <-ctx.Done():
		case <-time.After(t.Pause):
		}
	}
}

func (t *Teller) tellOnce(ctx context.Context, told Told, state State) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), farewell)
	defer cancel()
	told.State = state
	body, err := t.words(ctx, told)
	if err != nil {
		return err
	}
	return t.send(ctx, told.ID, body)
}

func lastChange(path string) time.Time {
	about, err := os.Stat(path)
	if err != nil {
		return time.Time{}
	}
	return about.ModTime()
}

func (t *Teller) words(ctx context.Context, told Told) ([]byte, error) {
	said := report{Program: Claude, State: told.State, Title: told.Title, Project: told.Project()}
	if here, isInTmux := t.Here(ctx); isInTmux {
		said.Tmux = &place{SessionID: here.SessionID, WindowID: here.WindowID}
		if title := titleIn(here.Title); title != "" {
			said.Title = title
		}
	}
	body, err := json.Marshal(said)
	if err != nil {
		return nil, fmt.Errorf("write what the agent does: %w", err)
	}
	return body, nil
}

func (t *Teller) report(ctx context.Context, told Told) error {
	body, err := t.words(ctx, told)
	if err != nil {
		return err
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

type note struct {
	state State
	mark  string
}

func (t *Teller) noted(id string) note {
	content, err := readSmall(filepath.Join(t.Folder, id))
	if err != nil {
		return note{}
	}
	state, mark, _ := strings.Cut(string(content), " ")
	return note{state: State(state), mark: mark}
}

func (t *Teller) write(id string, own note) error {
	if err := os.MkdirAll(t.Folder, folderMode); err != nil {
		return fmt.Errorf("remember what was told: %w", err)
	}
	t.tidy()
	if err := os.WriteFile(filepath.Join(t.Folder, id), []byte(string(own.state)+" "+own.mark), noteMode); err != nil {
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

func (t *Teller) forget(id string, own note) error {
	if t.noted(id) != own {
		return nil
	}
	if err := os.Remove(filepath.Join(t.Folder, id)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("forget what was told: %w", err)
	}
	return nil
}
