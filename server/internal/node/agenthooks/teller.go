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
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	notesName  = "agent-hooks"
	noteMode   = 0o600
	keptFor    = 7 * 24 * time.Hour
	route      = "/terminal-agents/"
	lookEvery  = 5 * time.Second
	waitsMost  = 12 * time.Hour
	nameless   = "Claude Code"
	settles    = 2 * time.Second
	windowEach = 6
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
	Window func(ctx context.Context, told Told) (tmux.Spot, bool)
	Shows  func(ctx context.Context, told Told, place tmux.Spot) bool
	Pause  time.Duration
	Settle time.Duration
	Agent  func() (isThere func() bool)
}

func NewTeller(hub Hub, stateFolder string) *Teller {
	return &Teller{Hub: hub, Folder: filepath.Join(stateFolder, notesName), Window: windowOf, Shows: isShown, Pause: lookEvery, Settle: settles, Agent: watchAgent}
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
	if told.Unless > 0 && !t.staysQuiet(ctx, told) {
		return nil
	}
	before := t.noted(told.ID)
	switch {
	case told.State == "", told.State == GoesOn && before.state == "", told.State == Done && (before.state == Done || before.state == Failed), told.State == Failed && before.state == Failed:
		return nil
	}
	own := note{state: told.State, mark: rand.Text()}
	if told.IsHurried {
		own.mark = before.mark
	}
	if err := t.write(told.ID, own); err != nil {
		return err
	}
	if told.IsHurried {
		return t.hurry(ctx, told, own)
	}
	return t.untilHeard(ctx, told, own)
}

type presence struct {
	agent     func() bool
	hasWindow func() bool
	looks     int
}

func windowOf(ctx context.Context, told Told) (tmux.Spot, bool) {
	if told.Program == Codex {
		return tmux.OnlyWindow(ctx, Codex, told.Folder)
	}
	return tmux.Here(ctx)
}

func isShown(ctx context.Context, told Told, place tmux.Spot) bool {
	if told.Program == Codex {
		return tmux.HasAgent(ctx, place, Codex)
	}
	return tmux.IsStillHere(ctx)
}

func (t *Teller) follow(ctx context.Context, told Told) *presence {
	followed := &presence{agent: t.Agent(), hasWindow: func() bool { return true }}
	if found, isInTmux := t.Window(ctx, told); isInTmux {
		followed.hasWindow = func() bool { return t.Shows(ctx, told, found) }
	}
	return followed
}

func (p *presence) isThere() bool {
	p.looks++
	return p.agent() && (p.looks%windowEach != 0 || p.hasWindow())
}

func (t *Teller) staysQuiet(ctx context.Context, told Told) bool {
	began, followed := time.Now(), t.follow(ctx, told)
	var seen time.Time
	for wait := min(t.Settle, told.Unless); ; wait = min(t.Pause, told.Unless-clock.AwakeSince(began)) {
		select {
		case <-ctx.Done():
			return false
		case <-time.After(wait):
		}
		now := lastChange(told.Transcript)
		if seen.IsZero() {
			seen = now
		}
		if !now.Equal(seen) || !followed.agent() {
			return false
		}
		if clock.AwakeSince(began) >= told.Unless {
			return followed.hasWindow()
		}
	}
}

func (t *Teller) hurry(ctx context.Context, told Told, own note) error {
	if err := t.tellOnce(ctx, told, own.state); err != nil {
		return err
	}
	return t.forget(told.ID, own)
}

func (t *Teller) untilHeard(ctx context.Context, told Told, own note) error {
	began, seen, followed := time.Now(), lastChange(told.Transcript), t.follow(ctx, told)
	var heard State
	failures, again := 0, began
	for {
		current := t.noted(told.ID)
		if current.mark != own.mark {
			return nil
		}
		isLast := ctx.Err() != nil || clock.AwakeSince(began) >= waitsMost
		isAnswered := told.State == Waits && !lastChange(told.Transcript).Equal(seen)
		if current.state != GoesOn && (isLast || isAnswered || !followed.isThere()) {
			current.state = GoesOn
			if err := t.write(told.ID, current); err != nil {
				return err
			}
			failures, again = 0, time.Now()
		}
		if heard != current.state && (isLast || clock.AwakeUntil(again) <= 0) {
			err := t.tellOnce(ctx, told, current.state)
			switch {
			case err == nil && current.state == GoesOn:
				return t.forget(told.ID, current)
			case err == nil && current.state != Waits:
				return nil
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
	said := report{Program: told.Program, State: told.State, Title: told.Title, Project: told.Project()}
	if here, isInTmux := t.Window(ctx, told); isInTmux {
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

func titleIn(pane string) string {
	title, isNamed := strings.CutPrefix(pane, signOfName)
	title = strings.TrimSpace(title)
	if !isNamed || title == nameless || secrecy.Guess(title) != secrecy.Nothing {
		return ""
	}
	return shorten.First(title, longestTitle)
}

func (t *Teller) send(ctx context.Context, id string, body []byte) (err error) {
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
