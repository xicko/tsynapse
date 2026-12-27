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
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	freshFor     = 10 * time.Minute
	mostUnsent   = 20
	shareAgain   = 5 * time.Second
	keptName     = "kept"
	aboutCopying = "clipboard"
)

type Sharing struct {
	IsOn     bool `json:"sharing"`
	Pictures bool `json:"pictures"`
}

type Paste struct {
	Clip pasted `json:"paste"`
}

type pasted struct {
	Text        string `json:"text,omitempty"`
	Picture     []byte `json:"picture,omitempty"`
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
	picture     []byte
	isSensitive bool
	at          time.Time
}

func (c *copied) isPicture() bool {
	return len(c.picture) > 0
}

type shared interface {
	Share(ctx context.Context, text string, sensitive bool) error
	SharePicture(ctx context.Context, content []byte) error
	Latest(ctx context.Context, withPictures bool) (clipboard.Clip, error)
	Picture(ctx context.Context, id string) ([]byte, error)
}

type copying struct {
	hub      shared
	isShared func(ctx context.Context) (Sharing, error)
	ownID    func(ctx context.Context) (string, error)
	language func(ctx context.Context) wording.Language
	say      func(line any) error
	logger   *slog.Logger

	wake        chan struct{}
	mutex       sync.Mutex
	sharing     Sharing
	asksWhether bool
	hasNewer    bool
	unsent      []*copied
	held        *copied
	heldAs      kept
	seen        string
	broken      error
}

func newCopying(shared shared, hub hub, language func(context.Context) wording.Language, say func(line any) error, logger *slog.Logger) *copying {
	isShared := func(ctx context.Context) (Sharing, error) {
		var settings struct {
			ClipboardShared               bool `json:"clipboardShared"`
			ClipboardPictures             bool `json:"clipboardPictures"`
			ClipboardPicturesByThemselves bool `json:"clipboardPicturesByThemselves"`
		}
		err := hub.Read(ctx, "/settings", nil, &settings)
		pictures := settings.ClipboardPictures && settings.ClipboardPicturesByThemselves
		return Sharing{IsOn: settings.ClipboardShared, Pictures: settings.ClipboardShared && pictures}, err
	}
	return &copying{hub: shared, isShared: isShared, ownID: whoAmI(hub), language: language, say: say, logger: logger, wake: make(chan struct{}, 1)}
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
	poke.Send(c.wake)
}

func (c *copying) hear(line said) {
	if line.Copied != "" {
		c.add(&copied{text: line.Copied, at: time.Now()})
	}
	if len(line.Picture) > 0 {
		c.add(&copied{picture: line.Picture, at: time.Now()})
	}
	if line.Share != "" {
		c.shareAnyway(line.Share)
	}
}

func (c *copying) tell(line any) {
	c.broken = c.say(line)
}

func (c *copying) add(one *copied) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if !c.sharing.IsOn || one.isPicture() && !c.sharing.Pictures {
		return
	}
	if one.isPicture() {
		c.unsent = slices.DeleteFunc(c.unsent, (*copied).isPicture)
	}
	c.unsent = append(c.unsent, one)
	c.unsent = slices.Delete(c.unsent, 0, max(0, len(c.unsent)-mostUnsent))
	c.ring()
}

func (c *copying) shareAnyway(id string) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if id != c.heldAs.ID {
		return
	}
	c.unsent = append(c.unsent, &copied{text: c.held.text, isSensitive: true, at: time.Now()})
	c.letGo()
	c.ring()
}

func (c *copying) letGo() {
	if c.heldAs.ID == "" {
		return
	}
	c.tell(LetGo{ID: c.heldAs.ID})
	c.tell(Withdrawal{Names: []string{keptName}})
	c.held, c.heldAs = nil, kept{}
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
	sharing, err := c.isShared(ctx)
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if err != nil {
		c.asksWhether = true
		return err
	}
	c.turn(sharing)
	return nil
}

func (c *copying) turn(sharing Sharing) {
	c.sharing = sharing
	if !sharing.IsOn {
		c.unsent = nil
		c.letGo()
	}
	if !sharing.Pictures {
		c.unsent = slices.DeleteFunc(c.unsent, (*copied).isPicture)
	}
	c.tell(sharing)
}

func (c *copying) next() (first *copied, isThere bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.unsent = slices.DeleteFunc(c.unsent, func(one *copied) bool { return clock.Since(one.at) > freshFor })
	if len(c.unsent) == 0 {
		return nil, false
	}
	return c.unsent[0], true
}

func (c *copying) send(ctx context.Context) error {
	for one, isThere := c.next(); isThere; one, isThere = c.next() {
		err := c.share(ctx, one)
		if errors.Is(err, clipboard.ErrAway) {
			return err
		}
		c.done(ctx, one, err)
	}
	return nil
}

func (c *copying) share(ctx context.Context, one *copied) error {
	if one.isPicture() {
		return c.hub.SharePicture(ctx, one.picture)
	}
	return c.hub.Share(ctx, one.text, one.isSensitive)
}

func (c *copying) done(ctx context.Context, one *copied, err error) {
	held, isHeld := errors.AsType[clipboard.HeldError](err)
	if isHeld {
		ctx = wording.ForReader(ctx, c.language(ctx))
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.unsent = slices.DeleteFunc(c.unsent, func(other *copied) bool { return other == one })
	switch {
	case isHeld:
		c.hold(ctx, one, held.Kind)
	case errors.Is(err, clipboard.ErrOff):
		c.turn(Sharing{})
	case err != nil:
		c.logger.Warn("what was copied stays on this computer", "error", err)
	}
}

func (c *copying) hold(ctx context.Context, one *copied, kind secrecy.Kind) {
	c.held, c.heldAs = one, kept{ID: uuid.NewString(), Kind: kind}
	c.tell(Held{Kept: c.heldAs})
	c.tell(Message{
		Name:  keptName,
		Title: say(ctx, wording.Say("Kept on this computer")),
		Body:  say(ctx, whyKept(kind)),
		About: About{Category: aboutCopying},
	})
	id := c.heldAs.ID
	time.AfterFunc(freshFor, func() { c.forget(id) })
}

func whyKept(kind secrecy.Kind) wording.Text {
	switch kind {
	case secrecy.Code:
		return wording.Say("What you copied looks like a one-time code, so your other devices did not get it. Open this to send it anyway.")
	case secrecy.Key:
		return wording.Say("What you copied looks like a key, so your other devices did not get it. Open this to send it anyway.")
	default:
		return wording.Say("What you copied looks like a password, so your other devices did not get it. Open this to send it anyway.")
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
	wants, withPictures := c.sharing.IsOn && c.hasNewer, c.sharing.Pictures
	c.hasNewer = false
	c.mutex.Unlock()
	if !wants {
		return nil
	}
	err := c.take(ctx, withPictures)
	if errors.Is(err, clipboard.ErrAway) {
		c.mutex.Lock()
		defer c.mutex.Unlock()
		c.hasNewer = true
		return err
	}
	if err != nil {
		c.logger.Debug("nothing comes from the clipboard of the hub", "reason", err)
	}
	return nil
}

func (c *copying) take(ctx context.Context, withPictures bool) error {
	own, err := c.ownID(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", clipboard.ErrAway, err)
	}
	latest, err := c.hub.Latest(ctx, withPictures)
	if err != nil {
		return err
	}
	isNews := latest.ID != c.seen && latest.DeviceID != own && clock.Since(latest.CopiedAt) <= freshFor
	news := pasted{Text: latest.Text, SecondsLeft: secondsLeft(latest)}
	if isNews && latest.Picture != nil {
		news.Picture, err = c.hub.Picture(ctx, latest.ID)
	}
	if err != nil {
		return err
	}
	c.seen = latest.ID
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if isNews && len(c.unsent) == 0 {
		news.SecondsOld = int(clock.Since(latest.CopiedAt).Seconds())
		c.tell(Paste{Clip: news})
	}
	return nil
}

func secondsLeft(latest clipboard.Clip) int {
	if !latest.Sensitive {
		return 0
	}
	return max(1, int(clock.Until(latest.ExpiresAt).Seconds()))
}
