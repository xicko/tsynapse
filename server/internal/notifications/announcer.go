package notifications

import (
	"context"
	"log/slog"
	"strconv"
	"sync"
	"time"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const (
	pushCategory  = "notification"
	pushTextLimit = 500

	tooLateToRing   = 10 * time.Minute
	mostAlone       = 3
	mostLiveAtOnce  = 5
	betweenLive     = 3 * time.Second
	copyUsefulFor   = 4 * time.Hour
	settleAfterLast = 5 * time.Second
	settleBetween   = 30 * time.Second
	announceTimeout = 10 * time.Second

	waitForOriginals = 3 * time.Second
)

var catchUpPace = gathering.Pace{Longest: time.Minute, Keep: 10 * time.Minute}

type heldMessage struct {
	message core.Message
	event   *occurrence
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
	chats   *conversations

	mutex sync.Mutex
	live  map[string]*rate.Limiter
}

func newAnnouncer(push core.Push, devices core.Devices, aliases appAliases, echoes *echoes, logger *slog.Logger, now func() time.Time) *announcer {
	made := &announcer{push: push, devices: devices, aliases: aliases, echoes: echoes, logger: logger, now: now, live: map[string]*rate.Limiter{}}
	made.events = newOccurrences(now)
	made.chats = newConversations(now)
	made.held = gathering.New(gathering.Pace{Longest: waitForOriginals}, made.release)
	made.missed = gathering.New(catchUpPace, made.catchUp)
	return made
}

func (a *announcer) announce(ctx context.Context, arrived arrivals) {
	sentAt := arrived.sentAt
	if sentAt.IsZero() {
		sentAt = a.now()
	}
	var missed []arrival
	for _, item := range arrived.items {
		if item.dismissed || item.silent || item.isUpdate {
			continue
		}
		appID := a.aliases.appOf(item.content.Platform, item.content.AppID)
		event, isCopy := a.events.note(arrived.sender.DeviceID, appID, item.content)
		if isCopy {
			continue
		}
		if sentAt.Sub(item.content.PostedAt) <= tooLateToRing && a.hasTurn(arrived.sender.DeviceID) {
			alone := a.aloneMessage(ctx, arrived.sender, item)
			alone.Urgent = true
			if a.events.isOftenOnSeveralDevices(appID) {
				a.hold(alone, event)
			} else {
				a.send(ctx, alone)
			}
			continue
		}
		missed = append(missed, item)
	}
	if len(missed) == 0 {
		return
	}
	settle := settleAfterLast
	if arrived.remaining > 0 {
		settle = settleBetween
	}
	a.missed.Add(arrived.sender.DeviceID, func(tally *catchUp) time.Duration {
		tally.sender = arrived.sender
		for _, item := range missed {
			tally.add(item, a.aliases.appOf(item.content.Platform, item.content.AppID), sentAt)
		}
		return settle
	})
}

func (a *announcer) hold(message core.Message, event *occurrence) {
	a.held.Add(message.Key, func(held *heldMessage) time.Duration {
		*held = heldMessage{message: message, event: event}
		return waitForOriginals
	})
}

func (a *announcer) release(_ string, held *heldMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), announceTimeout)
	defer cancel()
	held.message.AlreadyShownOn = a.events.devicesOf(held.event)
	a.send(ctx, held.message)
}

func (a *announcer) end() {
	a.held.End()
	a.missed.End()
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
	if tally.fitsAlone() {
		for _, item := range tally.takeAlone() {
			alone := a.aloneMessage(ctx, tally.sender, item)
			alone.Quiet = true
			a.send(ctx, alone)
		}
		return
	}
	a.send(ctx, core.Message{
		Title:           tally.title(core.CallerName(ctx, a.devices, tally.sender)),
		Body:            tally.text(),
		Category:        pushCategory,
		Key:             "catch-up:" + deviceID,
		Quiet:           true,
		GivesWay:        true,
		HappenedAt:      tally.last,
		Data:            map[string]string{"deviceId": deviceID, "since": inMilliseconds(tally.first), "until": inMilliseconds(tally.last)},
		ExcludeDeviceID: deviceID,
	})
}

func (a *announcer) aloneMessage(ctx context.Context, sender identity.Caller, item arrival) core.Message {
	app := appLabel(item.content, a.aliases.appOf(item.content.Platform, item.content.AppID))
	key, text := a.chats.add(sender.DeviceID, item)
	return core.Message{
		Title:           core.CallerName(ctx, a.devices, sender) + ": " + app,
		Body:            text,
		Category:        pushCategory,
		Key:             key,
		GivesWay:        true,
		OnComputers:     true,
		HappenedAt:      item.content.PostedAt,
		ExpiresAt:       a.now().Add(copyUsefulFor),
		Data:            map[string]string{"notificationId": item.id.String(), "deviceId": sender.DeviceID},
		ExcludeDeviceID: sender.DeviceID,
	}
}

func pushKey(id uuid.UUID) string {
	return "notification:" + id.String()
}

func (a *announcer) send(ctx context.Context, message core.Message) {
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
