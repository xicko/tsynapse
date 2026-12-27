package notifications

import (
	"context"
	"log/slog"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	pushCategory  = "notification"
	pushTextLimit = 500

	tooLateToRing   = 10 * time.Minute
	hadToWait       = 30 * time.Second
	mostAlone       = 3
	mostLiveAtOnce  = 3
	betweenLive     = 15 * time.Second
	copyUsefulFor   = 4 * time.Hour
	settleAfterLast = 5 * time.Second
	settleBetween   = 30 * time.Second
	announceTimeout = 10 * time.Second

	waitForOriginals = 3 * time.Second
)

var catchUpPace = gathering.Pace{Longest: time.Minute, Keep: 10 * time.Minute}

type heldMessage struct {
	message core.Message
	events  []*occurrence
}

type announcer struct {
	push    core.Push
	devices core.Devices
	aliases appAliases
	echoes  *echoes
	logger  *slog.Logger
	now     func() time.Time
	missed  *gathering.Gatherer[catchUp]
	held    *gathering.Gatherer[heldMessage]
	events  *occurrences
	memory  memory
	chats   *conversations

	summaries  summaries
	summing    context.Context
	stopAsking context.CancelFunc
	asked      sync.WaitGroup

	recalling  sync.Mutex
	isRecalled bool

	mutex    sync.Mutex
	live     map[string]*rate.Limiter
	caughtUp map[string]time.Time
}

func newAnnouncer(push core.Push, devices core.Devices, aliases appAliases, echoes *echoes, logger *slog.Logger, now func() time.Time) *announcer {
	made := &announcer{push: push, devices: devices, aliases: aliases, echoes: echoes, logger: logger, now: now, live: map[string]*rate.Limiter{}, caughtUp: map[string]time.Time{}}
	made.events = newOccurrences(now)
	made.memory = noMemory{}
	made.summaries = noSummaries{}
	made.summing, made.stopAsking = context.WithCancel(context.Background())
	made.chats = newConversations(now)
	made.held = gathering.New(gathering.Pace{Longest: waitForOriginals}, made.release)
	made.missed = gathering.New(catchUpPace, made.catchUp)
	return made
}

func (a *announcer) announce(ctx context.Context, arrived arrivals) {
	news, _ := a.recognise(ctx, arrived)
	a.tell(ctx, arrived, news)
}

func (a *announcer) tell(ctx context.Context, arrived arrivals, news []arrival) {
	sentAt := arrived.sentAt
	if sentAt.IsZero() {
		sentAt = a.now()
	}
	fresh, waited := a.sortOut(arrived, news, sentAt)
	missed := waited
	for _, item := range fresh {
		if a.hasTurn(arrived.sender.DeviceID) {
			a.ring(ctx, arrived.sender, item)
		} else {
			missed = append(missed, item)
		}
	}
	if len(missed) == 0 {
		return
	}
	settle := settleAfterLast
	if arrived.remaining > 0 {
		settle = settleBetween
	}
	a.missed.Add(arrived.sender.DeviceID, func(tally *catchUp) time.Duration {
		tally.sender, tally.remaining, tally.isNews = arrived.sender, arrived.remaining, true
		tally.rings = tally.rings || !tally.hasRung && slices.ContainsFunc(waited, func(item arrival) bool {
			return sentAt.Sub(item.content.PostedAt) <= tooLateToRing
		})
		for _, item := range missed {
			tally.add(item, a.aliases.appOf(item.content.Platform, item.content.AppID), sentAt)
		}
		return settle
	})
}

func (a *announcer) sortOut(arrived arrivals, news []arrival, sentAt time.Time) (fresh, waited []arrival) {
	wasAway := arrived.remaining > 0 || len(news) > 1 || a.isCatchingUp(arrived.sender.DeviceID)
	for _, item := range news {
		age := sentAt.Sub(item.content.PostedAt)
		if age > tooLateToRing || wasAway && age > hadToWait {
			waited = append(waited, item)
		} else {
			fresh = append(fresh, item)
		}
	}
	if len(waited) > 0 {
		a.startCatchingUp(arrived.sender.DeviceID)
	}
	return fresh, waited
}

func (a *announcer) isCatchingUp(deviceID string) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	last, isKnown := a.caughtUp[deviceID]
	return isKnown && a.now().Sub(last) < catchUpPace.Keep
}

func (a *announcer) startCatchingUp(deviceID string) {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.caughtUp[deviceID] = a.now()
}

func (a *announcer) ring(ctx context.Context, sender identity.Caller, item arrival) {
	alone := a.aloneMessage(ctx, sender, item)
	alone.Urgent = true
	app := a.aliases.keyOf(item.content.Platform, item.content.AppID)
	if a.events.isSharedBeyond(sender.DeviceID, app) {
		a.hold(alone, item.event)
	} else {
		a.send(ctx, alone, item.event)
	}
}

func (a *announcer) hold(message core.Message, event *occurrence) {
	a.held.Add(message.Key, func(held *heldMessage) time.Duration {
		held.message = message
		held.events = append(held.events, event)
		return waitForOriginals
	})
}

func (a *announcer) release(_ string, held *heldMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), announceTimeout)
	defer cancel()
	a.send(ctx, held.message, held.events...)
	held.events = nil
}

func (a *announcer) end() {
	a.stopAsking()
	a.held.End()
	a.missed.End()
	a.asked.Wait()
}

func (a *announcer) hasTurn(deviceID string) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.live[deviceID] == nil {
		a.live[deviceID] = rate.NewLimiter(rate.Every(betweenLive), mostLiveAtOnce)
	}
	return a.live[deviceID].AllowN(a.now(), 1)
}

func (a *announcer) catchUp(deviceID string, tally *catchUp) {
	ctx, cancel := context.WithTimeout(context.Background(), announceTimeout)
	defer cancel()
	rings := tally.takeRing()
	if tally.fitsAlone() {
		for index, item := range tally.takeAlone() {
			alone := a.aloneMessage(ctx, tally.sender, item)
			alone.Quiet = !rings || index > 0
			a.send(ctx, alone, item.event)
		}
		return
	}
	a.send(ctx, core.Message{
		Title:           wording.AsIs(tally.title(core.CallerName(ctx, a.devices, tally.sender))),
		Body:            wording.AsIs(tally.text()),
		Category:        pushCategory,
		Key:             "catch-up:" + deviceID,
		Quiet:           !rings,
		GivesWay:        true,
		HappenedAt:      tally.last,
		Data:            map[string]string{"deviceId": deviceID, "since": inMilliseconds(tally.first), "until": inMilliseconds(tally.last)},
		ExcludeDeviceID: deviceID,
		OnlyIfUnread:    !tally.isNews,
	}, tally.events...)
	tally.isNews = false
	if tally.deservesSummary() {
		a.sumUp(deviceID, tally)
	}
}

func (a *announcer) aloneMessage(ctx context.Context, sender identity.Caller, item arrival) core.Message {
	app := appLabel(item.content, a.aliases.appOf(item.content.Platform, item.content.AppID))
	key, text, shows := a.chats.add(sender.DeviceID, item)
	return core.Message{
		Title:           wording.AsIs(core.CallerName(ctx, a.devices, sender) + ": " + app),
		Body:            wording.AsIs(text),
		Category:        pushCategory,
		Key:             key,
		Bundle:          sender.DeviceID + "/" + a.aliases.keyOf(item.content.Platform, item.content.AppID),
		GivesWay:        true,
		OnComputers:     true,
		HappenedAt:      item.content.PostedAt,
		ExpiresAt:       a.now().Add(copyUsefulFor),
		Data:            map[string]string{"notificationId": item.id.String(), "deviceId": sender.DeviceID},
		Shows:           shows,
		ExcludeDeviceID: sender.DeviceID,
	}
}

func pushKey(id uuid.UUID) string {
	return "notification:" + id.String()
}

func pushKeys(ids []uuid.UUID) []string {
	keys := make([]string, 0, len(ids))
	for _, id := range ids {
		keys = append(keys, pushKey(id))
	}
	return keys
}

func (a *announcer) send(ctx context.Context, message core.Message, events ...*occurrence) {
	message.AlreadyShownOn, message.QuietOn = a.events.tell(message.Key, events)
	a.echoes.remember(message)
	if err := a.push.Send(ctx, message); err != nil {
		a.logger.Error("a mirrored notification was not pushed", "key", message.Key, "error", err)
	}
}

func appLabel(content NotificationContent, appID string) string {
	if content.AppName != "" {
		return content.AppName
	}
	return appID
}

func inMilliseconds(moment time.Time) string {
	return strconv.FormatInt(moment.UnixMilli(), 10)
}
