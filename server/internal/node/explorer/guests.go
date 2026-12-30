package explorer

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"regexp"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	guestsFile   = "explorer-guests.json"
	mostGuests   = 100
	guestsLast   = 3 * 24 * time.Hour
	halvesLast   = 10 * time.Minute
	lookForHalf  = time.Minute
	noteUseEvery = time.Minute
	busyAfter    = time.Minute
)

var guestID = regexp.MustCompile(`^[A-Z2-7]{26}$`)

type admission struct {
	ID       string                `json:"id"`
	Key      string                `json:"key"`
	SenderID string                `json:"senderId"`
	To       nodelink.ExplorerSpot `json:"to"`
	Half     string                `json:"half,omitempty"`
	HasHalf  bool                  `json:"hasHalf,omitempty"`
	UsedAt   time.Time             `json:"usedAt"`
}

type guest struct {
	admission

	turn        chan struct{}
	leaves      context.CancelFunc
	latest      int64
	writing     *writtenPiece
	savedAt     time.Time
	senderKey   string
	receiverKey string
}

type guests struct {
	folder *os.Root
	logger *slog.Logger

	mutex sync.Mutex
	all   map[string]*guest
	used  time.Time
}

func openGuests(folder string, logger *slog.Logger) (*guests, error) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, err
	}
	known := &guests{folder: root, logger: logger, all: map[string]*guest{}}
	content, err := root.ReadFile(guestsFile)
	if errors.Is(err, fs.ErrNotExist) {
		return known, nil
	}
	var kept []admission
	if err == nil {
		err = json.Unmarshal(content, &kept)
	}
	if err != nil {
		logger.Warn("files from other computers have to be sent again", "reason", err)
	}
	for _, one := range kept {
		known.all[one.ID] = &guest{admission: one, turn: make(chan struct{}, 1), savedAt: one.UsedAt}
	}
	return known, nil
}

func (g *guests) close() { _ = g.folder.Close() }

func (g *guests) save() error {
	kept := make([]admission, 0, len(g.all))
	for _, one := range g.all {
		kept = append(kept, one.admission)
	}
	return writeWhole(g.folder, guestsFile, kept)
}

func (g *guests) admit(asked nodelink.ExplorerAdmit) (string, error) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	for _, known := range g.all {
		if known.SenderID == asked.SenderID && known.Key == asked.Key {
			if known.To != asked.To {
				return "", errInvalid
			}
			return known.ID, nil
		}
	}
	if len(g.all) >= mostGuests {
		return "", errTooMuchWork
	}
	made := &guest{admission: admission{ID: rand.Text(), Key: asked.Key, SenderID: asked.SenderID, To: asked.To, UsedAt: clock.Now()}, turn: make(chan struct{}, 1), savedAt: time.Now()}
	g.all[made.ID] = made
	if err := g.save(); err != nil {
		delete(g.all, made.ID)
		return "", err
	}
	return made.ID, nil
}

func (g *guests) find(id, senderID string) (*guest, error) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	known := g.all[id]
	if known == nil || known.SenderID != senderID {
		return nil, errNoGuest
	}
	g.used, known.UsedAt = time.Now(), clock.Now()
	if clock.AwakeSince(known.savedAt) >= noteUseEvery {
		g.note(known)
	}
	return known, nil
}

func (g *guests) note(known *guest) {
	known.savedAt = time.Now()
	if err := g.save(); err != nil {
		g.logger.Warn("what another computer sends is not stored", "reason", err)
	}
}

func (g *guests) giveKeys(known *guest) (senderKey, receiverKey string) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	known.senderKey, known.receiverKey = rand.Text(), rand.Text()
	return known.senderKey, known.receiverKey
}

func (g *guests) withKey(senderID, key string) (id, receiverKey string, isKnown bool) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	for _, known := range g.all {
		if known.SenderID == senderID && known.senderKey != "" && subtle.ConstantTimeCompare([]byte(known.senderKey), []byte(key)) == 1 {
			return known.ID, known.receiverKey, true
		}
	}
	return "", "", false
}

func (g *guests) announceHalf(known *guest, folder string) error {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	if known.HasHalf && known.Half == folder {
		return nil
	}
	known.Half, known.HasHalf, known.savedAt = folder, true, time.Now()
	return g.save()
}

func (g *guests) forgetHalf(known *guest) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	known.Half, known.HasHalf = "", false
}

func (g *guests) forget(known *guest) {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	delete(g.all, known.ID)
	g.note(known)
}

func (g *guests) isBusy() bool {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return !g.used.IsZero() && clock.AwakeSince(g.used) < busyAfter
}

func (g *guests) list() []*guest {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return slices.Collect(maps.Values(g.all))
}

func (g *guests) quietFor(known *guest) time.Duration {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	return clock.Since(known.UsedAt)
}

func (g *guests) takeOver(known *guest, asked nodelink.ExplorerVisit, leaves context.CancelFunc) error {
	g.mutex.Lock()
	defer g.mutex.Unlock()
	beginsAnew := asked.Do == nodelink.VisitLook || asked.Do == nodelink.VisitLeave
	if asked.Number > 0 && asked.Number <= known.latest && !beginsAnew {
		return errOvertaken
	}
	if asked.Number > 0 {
		known.latest = asked.Number
	}
	if known.leaves != nil {
		known.leaves()
	}
	known.leaves = leaves
	return nil
}

func (g *guest) takeTurn(ctx context.Context) (release func(), err error) {
	select {
	case g.turn <- struct{}{}:
		return func() { <-g.turn }, nil
	case <-ctx.Done():
		return nil, errSlow
	}
}

func (e *Executor) keepGuests(ctx context.Context) {
	often := time.NewTicker(lookForHalf)
	defer often.Stop()
	for {
		e.tidyGuests(ctx)
		select {
		case <-ctx.Done():
			return
		case <-often.C:
		}
	}
}

func (e *Executor) tidyGuests(ctx context.Context) {
	for _, one := range e.guests.list() {
		quiet := e.guests.quietFor(one)
		if quiet < halvesLast {
			continue
		}
		err := e.takeHalfAway(ctx, one)
		if quiet >= guestsLast {
			e.sendAway(one, err)
		}
	}
}

func (e *Executor) sendGuestsAway() {
	for _, one := range e.guests.list() {
		e.sendAway(one, e.takeHalfAway(context.Background(), one))
	}
}

func (e *Executor) sendAway(one *guest, err error) {
	if err != nil {
		e.logger.Warn("a half file of another computer is left", "reason", err)
	}
	e.guests.forget(one)
}

func (e *Executor) takeHalfAway(ctx context.Context, one *guest) error {
	_, err := throughPlace(ctx, one.place(), diskPatience, func() (struct{}, error) {
		release, err := one.takeTurn(ctx)
		if err != nil {
			return struct{}{}, err
		}
		defer release()
		return struct{}{}, e.dropHalf(ctx, one)
	})
	return err
}

func (e *Executor) dropHalf(ctx context.Context, one *guest) error {
	if !one.HasHalf {
		return nil
	}
	_ = one.writing.settled()
	one.writing = nil
	folder, err := e.folderOf(ctx, one, one.Half)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = folder.Close() }()
	if err := removed(folder, one.half()); err != nil {
		return err
	}
	e.guests.forgetHalf(one)
	return nil
}

func (g *guest) half() string { return partStart + g.ID + partEnd }
