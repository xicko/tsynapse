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
	lookEvery  = 5 * time.Second
	waitsMost  = 12 * time.Hour
	nameless   = "Claude Code"
	settles    = 2 * time.Second
	windowEach = 6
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
	Here   func(ctx context.Context) (tmux.Spot, bool)
	Pause  time.Duration
	Settle time.Duration
}

func NewTeller(hub Hub, stateFolder string) *Teller {
	return &Teller{Hub: hub, Folder: filepath.Join(stateFolder, notesName), Here: tmux.Here, Pause: lookEvery, Settle: settles}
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
	if told.State == GoesOn {
		own.mark = before.mark
	}
	if err := t.write(told.ID, own); err != nil {
		return err
	}
	if told.IsHurried {
		return t.hurry(ctx, told, own)
	}
	if err := t.report(ctx, told); err != nil {
		if before.state == Waits || before.state == GoesOn {
			return errors.Join(err, t.write(told.ID, note{state: GoesOn, mark: own.mark}))
		}
		return errors.Join(err, t.forget(told.ID, own))
	}
	return nil
}

type presence struct {
	agent     func() bool
	hasWindow func() bool
	looks     int
}

func (t *Teller) follow(ctx context.Context) *presence {
	followed := &presence{agent: t.Agent(), hasWindow: func() bool { return true }}
	if _, isInTmux := t.Here(ctx); isInTmux {
		followed.hasWindow = func() bool {
			_, isStill := t.Here(ctx)
			return isStill
		}
	}
	return followed
}

func (p *presence) isThere() bool {
	p.looks++
	return p.agent() && (p.looks%windowEach != 0 || p.hasWindow())
}

func (t *Teller) staysQuiet(ctx context.Context, told Told) bool {
	began, followed := time.Now(), t.follow(ctx)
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

func (t *Teller) untilAnswered(ctx context.Context, told Told, seen time.Time) error {
	began, followed := time.Now(), t.follow(ctx)
	for clock.AwakeSince(began) < waitsMost && ctx.Err() == nil && followed.isThere() {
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

func (t *Teller) report(ctx context.Context, told Told) error {
	said := report{Program: told.Program, State: told.State, Title: told.Title, Project: told.Project()}
	if here, isInTmux := t.Here(ctx); isInTmux {
		said.Tmux = &place{SessionID: here.SessionID, WindowID: here.WindowID}
		if title := titleIn(here.Title, told.Project()); title != "" {
			said.Title = title
		}
	}
	body, err := json.Marshal(said)
	if err != nil {
		return nil, fmt.Errorf("write what the agent does: %w", err)
	}
	return body, nil
}

func titleIn(pane, project string) string {
	title := strings.TrimSpace(strings.TrimLeftFunc(pane, func(letter rune) bool { return !unicode.IsLetter(letter) && !unicode.IsDigit(letter) }))
	title = strings.TrimSuffix(title, projectEnd+project)
	computer, _ := os.Hostname()
	if title == nameless || title == computer || title == project || secrecy.Guess(title) != secrecy.Nothing {
		return ""
	}
	return shortened(title)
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
