package push

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

const (
	beforeUnlockCategory = "before-unlock"
	beforeUnlockKey      = "beforeUnlock"

	waitsAloud   = "aloud"
	waitsQuietly = "quietly"
	nothingWaits = "nothing"

	sameWordAgainAfter = 15 * time.Minute
)

type lockedPhone struct {
	aloud      bool
	looksAgain bool
	told       string
	toldAt     time.Time
}

type beforeUnlock struct {
	now      func() time.Time
	pace     pace
	gatherer *gathering.Gatherer[struct{}]

	mutex        sync.Mutex
	phones       map[string]*lockedPhone
	lastToldLoud map[string]time.Time
}

func newBeforeUnlock(pace pace, now func() time.Time, send func(deviceID string, outgoing message)) *beforeUnlock {
	made := &beforeUnlock{now: now, pace: pace, phones: map[string]*lockedPhone{}, lastToldLoud: map[string]time.Time{}}
	made.gatherer = gathering.New(gathering.Pace{Longest: pace.untilAway}, func(deviceID string, _ *struct{}) {
		if id, err := uuid.NewV7(); err == nil {
			send(deviceID, message{id: id.String(), Message: core.Message{
				Category:  beforeUnlockCategory,
				Key:       beforeUnlockCategory,
				GivesWay:  true,
				ExpiresAt: made.now().Add(usefulFor),
			}})
		}
	})
	return made
}

func (b *beforeUnlock) sent(deviceID string, outgoing message) {
	if outgoing.Category == ringCategory {
		return
	}
	b.mutex.Lock()
	phone := b.phones[deviceID]
	if phone == nil {
		phone = &lockedPhone{}
		b.phones[deviceID] = phone
	}
	phone.aloud = phone.aloud || !outgoing.Quiet
	phone.looksAgain = true
	b.mutex.Unlock()
	b.lookAfter(deviceID, b.pace.withdrawals)
}

func (b *beforeUnlock) tookBack(deviceID string) {
	b.mutex.Lock()
	phone := b.phones[deviceID]
	b.mutex.Unlock()
	if phone != nil {
		b.lookAfter(deviceID, b.pace.withdrawals)
	}
}

func (b *beforeUnlock) lookAfter(deviceID string, settle time.Duration) {
	b.gatherer.Add(deviceID, func(*struct{}) time.Duration { return settle })
}

func (b *beforeUnlock) isOnline(deviceID string) {
	b.mutex.Lock()
	phone := b.phones[deviceID]
	looksAgain := phone != nil && phone.looksAgain
	if looksAgain {
		phone.looksAgain, phone.told = false, ""
	} else {
		delete(b.phones, deviceID)
	}
	b.mutex.Unlock()
	if looksAgain {
		b.lookAfter(deviceID, b.pace.untilAway)
	}
}

func (b *beforeUnlock) forget(deviceID string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	delete(b.phones, deviceID)
	delete(b.lastToldLoud, deviceID)
}

func (b *beforeUnlock) wordFor(deviceID string, somethingWaits bool) string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	phone := b.phones[deviceID]
	if phone == nil {
		return ""
	}
	word := nothingWaits
	switch {
	case somethingWaits && phone.aloud:
		word = waitsAloud
	case somethingWaits:
		word = waitsQuietly
	case phone.told == "":
		delete(b.phones, deviceID)
		return ""
	}
	if word == waitsAloud && word != phone.told && b.isRecent(b.lastToldLoud[deviceID]) {
		word = waitsQuietly
	}
	if word == phone.told && b.isRecent(phone.toldAt) {
		return ""
	}
	return word
}

func (b *beforeUnlock) isRecent(then time.Time) bool {
	return b.now().Sub(then) < sameWordAgainAfter
}

func (b *beforeUnlock) told(deviceID, word string) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	if word == waitsAloud {
		b.lastToldLoud[deviceID] = b.now()
	}
	phone := b.phones[deviceID]
	switch {
	case phone == nil:
	case word == nothingWaits:
		delete(b.phones, deviceID)
	default:
		phone.told, phone.toldAt = word, b.now()
	}
}

func (c *courier) tellBeforeUnlock(ctx context.Context, known store.ListPushTokensRow, outgoing message) error {
	device, err := c.devices.Find(ctx, known.DeviceID)
	switch {
	case errors.Is(err, core.ErrNotFound):
		c.beforeUnlock.forget(known.DeviceID)
		return nil
	case err != nil:
		return &failure{provider: providerStore, cause: fmt.Errorf("look whether the phone is online: %w", err)}
	case device.Online:
		c.beforeUnlock.isOnline(known.DeviceID)
		return nil
	}
	word := c.beforeUnlock.wordFor(known.DeviceID, len(c.withdrawals.ledger.unreadOn(known.DeviceID)) > 0)
	if word == "" {
		return nil
	}
	outgoing.Urgent = word == waitsAloud
	outgoing.Data = map[string]string{beforeUnlockKey: word}
	if err := c.fcm.send(ctx, newFCMSignal(known.Token, outgoing, c.now()).sealedWith(known.SealKey)); err != nil {
		return err
	}
	c.beforeUnlock.told(known.DeviceID, word)
	return nil
}
