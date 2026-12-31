package push

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const providerStore = "the database"

var (
	errLaneFull = errors.New("too many messages are waiting for this target")
	errNoToken  = errors.New("the device no longer takes push messages")
)

type courier struct {
	fcm      *fcmSender
	ntfy     *ntfySender
	bark     *barkSender
	queries  *store.Queries
	logger   *slog.Logger
	now      func() time.Time
	pace     pace
	stopping <-chan struct{}
	lanes    *lanes
	shelf    *shelf
	copies   *shelf
	mirrored *rate.Limiter
	outcomes *outcomes
	follow   follower

	devices  core.Devices
	settings core.Settings

	withdrawals  *withdrawals
	nudges       map[core.NudgeAbout]*nudges
	beforeUnlock *beforeUnlock

	mutex sync.Mutex
	left  []leftMessage
}

func newCourier(work context.Context, queries *store.Queries, logger *slog.Logger, now func() time.Time, pace pace, ledger *ledger, stopping <-chan struct{}) *courier {
	made := &courier{queries: queries, logger: logger, now: now, pace: pace, stopping: stopping, shelf: newShelf(shelfForYielding, shelfForQuiet), copies: newShelf(shelfForCopies, shelfForCopies), mirrored: mirroredShare(""), outcomes: &outcomes{}, follow: nobodyFollows}
	made.lanes = newLanes(func(key target, alarm <-chan struct{}) {
		made.serve(work, key, alarm, func(outgoing message) error { return made.send(work, key, outgoing) })
	})
	toPhone := func(deviceID string, outgoing message) {
		made.enqueue(phone(deviceID), outgoing)
	}
	made.withdrawals = newWithdrawals(ledger, pace.withdrawals, now, toPhone)
	made.nudges = map[core.NudgeAbout]*nudges{
		core.NudgeFiles:     newNudges(core.NudgeFiles, pace.nudges, now, toPhone),
		core.NudgeClipboard: newNudges(core.NudgeClipboard, pace.copies, now, toPhone),
		core.NudgeAnswers:   newNudges(core.NudgeAnswers, pace.answers, now, toPhone),
		core.NudgeOffers:    newNudges(core.NudgeOffers, pace.offers, now, toPhone),
		core.NudgeLock:      newNudges(core.NudgeLock, pace.nudges, now, toPhone),
		core.NudgeOnlookers: newNudges(core.NudgeOnlookers, pace.answers, now, toPhone),

		core.NudgeMockLocation: newNudges(core.NudgeMockLocation, pace.answers, now, toPhone),
	}
	made.beforeUnlock = newBeforeUnlock(pace, now, toPhone)
	return made
}

func (c *courier) dispatch(ctx context.Context, outgoing message) error {
	wanted := store.ListPushTokensParams{
		Providers:         c.providers(),
		OnlyDeviceID:      outgoing.OnlyDeviceID,
		ExcludedDeviceIds: append([]string{outgoing.ExcludeDeviceID}, outgoing.AlreadyShownOn...),
		OnlyShowingWork:   outgoing.Category == core.CategoryAgentsAtWork,
		AlsoWithoutAccess: outgoing.isForLostPhones(),
	}
	registered, err := c.listTokens(ctx, wanted)
	if err != nil {
		return err
	}
	var targets []target
	if c.ntfy != nil && outgoing.isShown() && outgoing.OnlyDeviceID == "" && (!outgoing.GivesWay || c.mirrored.AllowN(c.now(), 1)) {
		targets = append(targets, target{provider: providerNtfy})
	}
	for _, row := range registered {
		if row.Provider == providerBark && (outgoing.GivesWay || outgoing.Category == core.CategoryNotification) && !row.Mirrored {
			continue
		}
		targets = append(targets, target{provider: row.Provider, deviceID: row.DeviceID})
	}
	outgoing.QuietOn = slices.Concat(outgoing.QuietOn, c.phonesAtRest(ctx, outgoing, targets))
	c.begins(ctx, outgoing, targets)
	for _, to := range targets {
		c.enqueue(to, outgoing.on(to.deviceID))
	}
	return nil
}

func (c *courier) providers() []string {
	if c.fcm == nil {
		return []string{providerBark}
	}
	return []string{providerFCM, providerBark}
}

func (c *courier) enqueue(key target, outgoing message) {
	pushedOut, replaced, accepted := c.lanes.add(key, outgoing)
	for _, left := range pushedOut {
		c.drop(key, left, errPushedOut)
	}
	for _, older := range replaced {
		c.ends(older, key, core.DeliveryDropped)
	}
	if !accepted {
		c.drop(key, outgoing, errLaneFull)
	}
}

func (c *courier) serve(ctx context.Context, key target, alarm <-chan struct{}, send func(message) error) {
	failures := 0
	for {
		next, expired, found := c.lanes.next(key, c.now())
		for _, late := range expired {
			c.drop(key, late, errExpired)
		}
		if !found {
			return
		}
		if !c.mayBegin(key, next) {
			c.ends(next, key, core.DeliveryDropped)
			continue
		}
		next.attempts++
		err := send(next)
		c.outcomes.note(key.provider, err, c.now())
		if err == nil {
			failures = 0
			c.ends(next, key, core.DeliverySent)
			continue
		}
		if ctx.Err() != nil {
			c.leave(key, next, err)
			continue
		}
		delay, again := c.pace.next(failures+1, err, c.now())
		if !again {
			c.drop(key, next, err)
			continue
		}
		failures++
		if !c.pause(ctx, delay, interruptedBy(alarm, err)) {
			c.leave(key, next, err)
			continue
		}
		if !c.lanes.putBack(key, next, c.pace.stepsAside(next, err)) {
			c.ends(next, key, core.DeliveryDropped)
		}
	}
}

func (c *courier) drop(key target, unsent message, reason error) {
	logDropped(c.logger, key, unsent, reason)
	c.ends(unsent, key, core.DeliveryDropped)
}

func (c *courier) mayBegin(key target, next message) bool {
	return !next.isShown() || c.withdrawals.ledger.begin(key, next)
}

func (c *courier) leave(key target, outgoing message, err error) {
	if outgoing.GivesWay {
		logDropped(c.logger, key, outgoing, err)
		return
	}
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.left = append(c.left, leftMessage{target: key, message: outgoing, reason: err})
}

func interruptedBy(alarm <-chan struct{}, err error) <-chan struct{} {
	var failed *failure
	if errors.As(err, &failed) && failed.namesDelay() {
		return nil
	}
	return alarm
}

func (c *courier) pause(ctx context.Context, delay time.Duration, alarm <-chan struct{}) bool {
	due := time.Now().Add(delay)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-alarm:
		return true
	case <-c.stopping:
	}
	if clock.AwakeUntil(due) > c.pace.drain {
		return false
	}
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (c *courier) send(ctx context.Context, key target, outgoing message) error {
	outgoing.language = languageOf(ctx, c.devices, key.deviceID)
	switch key.provider {
	case providerNtfy:
		return c.ntfy.send(ctx, outgoing)
	case providerBark:
		return c.sendToBark(ctx, key.deviceID, outgoing)
	default:
		return c.sendToDevice(ctx, key.deviceID, outgoing)
	}
}

func languageOf(ctx context.Context, devices core.Devices, deviceID string) wording.Language {
	if devices == nil || deviceID == "" {
		return wording.English
	}
	device, err := devices.Find(ctx, deviceID)
	if err != nil {
		return wording.English
	}
	return device.Language
}

func (c *courier) sendToDevice(ctx context.Context, deviceID string, outgoing message) error {
	current, err := c.listTokens(ctx, store.ListPushTokensParams{Providers: []string{providerFCM}, OnlyDeviceID: deviceID, AlsoWithoutAccess: outgoing.isForLostPhones()})
	if err != nil {
		return &failure{provider: providerStore, cause: err}
	}
	if len(current) == 0 {
		return errNoToken
	}
	known := current[0]
	token := known.Token
	drawsItself := known.Accepts == acceptsData
	switch {
	case outgoing.Category == core.CategoryBeforeUnlock && drawsItself:
		err = c.tellBeforeUnlock(ctx, known, outgoing)
	case !outgoing.isShown() && drawsItself:
		err = c.sendSignal(ctx, known, outgoing)
	case !outgoing.isShown():
		return nil
	case drawsItself:
		err = c.sendWhileThereIsRoom(ctx, c.shelf, deviceID, outgoing, newFCMDataMessage(token, outgoing, c.now()).sealedWith(known.SealKey))
	default:
		err = c.fcm.send(ctx, newFCMMessage(token, outgoing, c.now()))
	}
	var refused *failure
	if !errors.As(err, &refused) || refused.code != fcmUnregistered {
		return err
	}
	forgotten, err := c.forgetToken(ctx, token)
	if err != nil {
		return err
	}
	if forgotten {
		c.logger.Info("forgot an expired push token", "provider", providerFCM, "device", deviceID)
	}
	refused.outdated = !forgotten
	return refused
}

func (c *courier) sendSignal(ctx context.Context, known store.ListPushTokensRow, outgoing message) error {
	made := newFCMSignal(known.Token, outgoing, c.now()).sealedWith(known.SealKey)
	if isAbout(outgoing, core.NudgeClipboard) {
		return c.sendWhileThereIsRoom(ctx, c.copies, known.DeviceID, outgoing, made)
	}
	return c.fcm.send(ctx, made)
}

func (c *courier) sendWhileThereIsRoom(ctx context.Context, room *shelf, deviceID string, outgoing message, made fcmMessage) error {
	if !room.hasRoom(deviceID, outgoing, c.now()) {
		made.Android.TimeToLive = nowOrNever
		return c.fcm.send(ctx, made)
	}
	err := c.fcm.send(ctx, made)
	if err == nil {
		room.put(deviceID, outgoing)
		if c.beforeUnlock != nil && outgoing.isShown() {
			c.beforeUnlock.sent(deviceID, outgoing)
		}
	}
	return err
}

func (c *courier) listTokens(ctx context.Context, wanted store.ListPushTokensParams) ([]store.ListPushTokensRow, error) {
	ctx, cancel := context.WithTimeout(ctx, c.pace.storeLimit)
	defer cancel()
	tokens, err := c.queries.ListPushTokens(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("list push tokens: %w", err)
	}
	return tokens, nil
}

func (c *courier) forgetToken(ctx context.Context, token string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, c.pace.storeLimit)
	defer cancel()
	deleted, err := c.queries.ForgetPushToken(ctx, store.ForgetPushTokenParams{Provider: providerFCM, Token: token})
	if err != nil {
		return false, fmt.Errorf("forget an expired push token: %w", err)
	}
	return deleted > 0, nil
}

func logDropped(logger *slog.Logger, key target, outgoing message, err error) {
	logMessage(logger, "dropped a push message", key, outgoing, err)
}

func logMessage(logger *slog.Logger, text string, key target, outgoing message, err error) {
	logger.Warn(text,
		"provider", key.provider,
		"device", key.deviceID,
		"message", outgoing.id,
		"category", outgoing.Category,
		"attempts", outgoing.attempts,
		"error", err,
	)
}
