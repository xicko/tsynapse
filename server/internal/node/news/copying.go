package news

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/node/clipboard"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	freshFor     = 10 * time.Minute
	mostUnsent   = 20
	shareAgain   = 5 * time.Second
	keptName     = "kept"
	aboutCopying = "clipboard"
)

type Sharing struct {
	IsOn bool `json:"sharing"`
}

type Paste struct {
	Clip pasted `json:"paste"`
}

type pasted struct {
	Text        string `json:"text"`
	SecondsOld  int    `json:"secondsOld"`
	SecondsLeft int    `json:"secondsLeft,omitempty"`
}

type Held struct {
	Kept kept `json:"kept"`
}

type kept struct {
	ID   string       `json:"id"`
	Kind secrecy.Kind `json:"kind"`
}

type LetGo struct {
	ID string `json:"letGo"`
}

type copied struct {
	text        string
	isSensitive bool
	at          time.Time
}

type shared interface {
	Share(ctx context.Context, text string, sensitive bool) error
	Latest(ctx context.Context) (clipboard.Clip, error)
}

type copying struct {
	hub      shared
	isShared func(ctx context.Context) (bool, error)
	ownID    func(ctx context.Context) (string, error)
	say      func(line any) error
	logger   *slog.Logger

	wake        chan struct{}
	mutex       sync.Mutex
	isOn        bool
	asksWhether bool
	hasNewer    bool
	unsent      []copied
	held        copied
	heldAs      kept
	seen        string
	broken      error
}

func newCopying(shared shared, hub hub, say func(line any) error, logger *slog.Logger) *copying {
	isShared := func(ctx context.Context) (bool, error) {
		var settings struct {
			ClipboardShared bool `json:"clipboardShared"`
		}
		err := hub.Read(ctx, "/settings", nil, &settings)
		return settings.ClipboardShared, err
	}
	return &copying{hub: shared, isShared: isShared, ownID: whoAmI(hub), say: say, logger: logger, wake: make(chan struct{}, 1)}
}

func (c *copying) receive(event events.Type) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	switch event {
	case events.Ready, events.SettingsUpdated:
		c.asksWhether, c.hasNewer = true, true
	case events.ClipboardUpdated:
		c.hasNewer = true
	default:
		return
	}
	c.ring()
}

func (c *copying) ring() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

func (c *copying) hear(line said) {
	if line.Copied != "" {
		c.add(line.Copied)
	}
	if line.Share != "" {
		c.shareAnyway(line.Share)
	}
}

func (c *copying) tell(line any) {
	c.broken = c.say(line)
}

func (c *copying) add(text string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.isOn {
		return
	}
	c.unsent = append(c.unsent, copied{text: text, at: time.Now()})
	c.unsent = slices.Delete(c.unsent, 0, max(0, len(c.unsent)-mostUnsent))
	c.ring()
}

func (c *copying) shareAnyway(id string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if id != c.heldAs.ID {
		return
	}
	c.unsent = append(c.unsent, copied{text: c.held.text, isSensitive: true, at: time.Now()})
	c.letGo()
	c.ring()
}

func (c *copying) letGo() {
	if c.heldAs.ID == "" {
		return
	}
	c.tell(LetGo{ID: c.heldAs.ID})
	c.tell(Withdrawal{Names: []string{keptName}})
	c.held, c.heldAs = copied{}, kept{}
}

func (c *copying) run(ctx context.Context) error {
	c.ring()
	for {
		if err := wait(ctx, c.wake); err != nil {
			return err
		}
		err := c.look(ctx)
		if broken := c.failure(); broken != nil {
			return fmt.Errorf("pass on what was copied: %w", broken)
		}
		if err != nil && ctx.Err() == nil {
			c.logger.Debug("the clipboard waits for the hub", "error", err)
			time.AfterFunc(shareAgain, c.ring)
		}
	}
}

func (c *copying) failure() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.broken
}

func (c *copying) look(ctx context.Context) error {
	if err := c.askWhether(ctx); err != nil {
		return err
	}
	if err := c.send(ctx); err != nil {
		return err
	}
	return c.fetch(ctx)
}

func (c *copying) askWhether(ctx context.Context) error {
	c.mutex.Lock()
	asks := c.asksWhether
	c.asksWhether = false
	c.mutex.Unlock()
	if !asks {
		return nil
	}
	isOn, err := c.isShared(ctx)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if err != nil {
		c.asksWhether = true
		return err
	}
	c.turn(isOn)
	return nil
}

func (c *copying) turn(on bool) {
	c.isOn = on
	if !on {
		c.unsent = nil
		c.letGo()
	}
	c.tell(Sharing{IsOn: on})
}

func (c *copying) next() (first copied, isThere bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.unsent = slices.DeleteFunc(c.unsent, func(one copied) bool { return clock.Since(one.at) > freshFor })
	if len(c.unsent) == 0 {
		return copied{}, false
	}
	return c.unsent[0], true
}

func (c *copying) send(ctx context.Context) error {
	for one, isThere := c.next(); isThere; one, isThere = c.next() {
		err := c.hub.Share(ctx, one.text, one.isSensitive)
		if errors.Is(err, clipboard.ErrAway) {
			return err
		}
		c.done(one, err)
	}
	return nil
}

func (c *copying) done(one copied, err error) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.unsent = slices.DeleteFunc(c.unsent, func(other copied) bool { return other == one })
	held, isHeld := errors.AsType[clipboard.HeldError](err)
	switch {
	case isHeld:
		c.hold(one, held.Kind)
	case errors.Is(err, clipboard.ErrOff):
		c.turn(false)
	case err != nil:
		c.logger.Warn("a copied text stays on this computer", "error", err)
	}
}

func (c *copying) hold(one copied, kind secrecy.Kind) {
	c.held, c.heldAs = one, kept{ID: uuid.NewString(), Kind: kind}
	c.tell(Held{Kept: c.heldAs})
	c.tell(Message{
		Name:  keptName,
		Title: "Kept on this computer",
		Body:  "What you copied looks like " + nameOf(kind) + ", so your other devices did not get it. Open this to send it anyway.",
		About: About{Category: aboutCopying},
	})
	id := c.heldAs.ID
	time.AfterFunc(freshFor, func() { c.forget(id) })
}

func nameOf(kind secrecy.Kind) string {
	switch kind {
	case secrecy.Code:
		return "a one-time code"
	case secrecy.Key:
		return "a key"
	default:
		return "a password"
	}
}

func (c *copying) forget(id string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.heldAs.ID == id {
		c.letGo()
	}
}

func (c *copying) fetch(ctx context.Context) error {
	c.mutex.Lock()
	wants := c.isOn && c.hasNewer
	c.hasNewer = false
	c.mutex.Unlock()
	if !wants {
		return nil
	}
	latest, own, err := c.readLatest(ctx)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if errors.Is(err, clipboard.ErrAway) {
		c.hasNewer = true
		return err
	}
	if err != nil {
		c.logger.Debug("nothing comes from the clipboard of the hub", "reason", err)
		return nil
	}
	age := clock.Since(latest.CopiedAt)
	isNews := latest.ID != c.seen && latest.DeviceID != own && age <= freshFor && len(c.unsent) == 0
	c.seen = latest.ID
	if isNews {
		c.tell(Paste{Clip: pasted{Text: latest.Text, SecondsOld: int(age.Seconds()), SecondsLeft: secondsLeft(latest)}})
	}
	return nil
}

func (c *copying) readLatest(ctx context.Context) (latest clipboard.Clip, own string, err error) {
	own, err = c.ownID(ctx)
	if err != nil {
		return latest, "", fmt.Errorf("%w: %w", clipboard.ErrAway, err)
	}
	latest, err = c.hub.Latest(ctx)
	return latest, own, err
}

func secondsLeft(latest clipboard.Clip) int {
	if !latest.Sensitive {
		return 0
	}
	return max(1, int(clock.Until(latest.ExpiresAt).Seconds()))
}
