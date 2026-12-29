package notifications

import (
	"cmp"
	"context"
	"strings"
	"sync"
	"time"
	"unicode"

	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/secrecy"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	codeData      = "code"
	codeUsefulFor = 10 * time.Minute

	mostCodesAtOnce  = 3
	betweenCodes     = 5 * time.Minute
	mostCodeSenders  = 200
	threeDigitsTwice = 6
)

func loginCodeIn(title, body string) string {
	if strings.ContainsFunc(title, unicode.IsNumber) {
		return cmp.Or(secrecy.LoginCode(body), secrecy.LoginCode(title))
	}
	return secrecy.LoginCode(title + "\n" + body)
}

func freshCodeIn(content NotificationContent, now time.Time) string {
	if now.Sub(content.PostedAt) >= codeUsefulFor {
		return ""
	}
	return loginCodeIn(content.Title, content.Body)
}

func (a *announcer) tellCodes(ctx context.Context, sender identity.Caller, news []arrival) (others []arrival) {
	for _, item := range news {
		code := freshCodeIn(item.content, a.now())
		if code != "" && a.codes.take(sender.DeviceID, item.content, code) {
			a.chats.addCode(sender.DeviceID, item)
			a.send(ctx, a.codeMessage(ctx, sender, item, code), item.event)
		} else if item.isLoud() {
			others = append(others, item)
		}
	}
	return others
}

func (a *announcer) codeMessage(ctx context.Context, sender identity.Caller, item arrival, code string) core.Message {
	app := appLabel(item.content, a.aliases.appOf(item.content.Platform, item.content.AppID))
	from := core.CallerName(ctx, a.devices, sender) + ": " + app
	ends := a.now().Add(codeUsefulFor)
	return core.Message{
		Title:           wording.AsIs(spaced(code) + " · " + cmp.Or(item.content.Title, app)),
		Body:            wording.AsIs(shorten.To(item.content.Body, pushTextLimit) + "\n" + from),
		Category:        core.CategoryNotification,
		Key:             pushKey(item.id),
		Bundle:          sender.DeviceID + "/" + a.aliases.keyOf(item.content.Platform, item.content.AppID),
		Urgent:          true,
		RingsAnyway:     true,
		OnComputers:     true,
		HappenedAt:      item.content.PostedAt,
		ExpiresAt:       ends,
		EndsAt:          ends,
		Data:            map[string]string{"notificationId": item.id.String(), "deviceId": sender.DeviceID, codeData: code},
		ExcludeDeviceID: sender.DeviceID,
	}
}

func spaced(code string) string {
	if len(code) != threeDigitsTwice || strings.ContainsFunc(code, unicode.IsLetter) {
		return code
	}
	return code[:3] + " " + code[3:]
}

type codeSender struct {
	deviceID, appID, title string
}

type codeTurns struct {
	now   func() time.Time
	mutex sync.Mutex
	known map[codeSender]*codeTurn
}

type codeTurn struct {
	*rate.Limiter

	last string
	at   time.Time
}

func newCodeTurns(now func() time.Time) *codeTurns {
	return &codeTurns{now: now, known: map[codeSender]*codeTurn{}}
}

func (c *codeTurns) take(deviceID string, content NotificationContent, code string) bool {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	from := codeSender{deviceID: deviceID, appID: content.AppID, title: content.Title}
	turn := c.known[from]
	if turn == nil {
		c.makeRoom()
		turn = &codeTurn{Limiter: rate.NewLimiter(rate.Every(betweenCodes), mostCodesAtOnce)}
		c.known[from] = turn
	}
	if turn.last == code && c.now().Sub(turn.at) < codeUsefulFor || !turn.AllowN(c.now(), 1) {
		return false
	}
	turn.last, turn.at = code, c.now()
	return true
}

func (c *codeTurns) makeRoom() {
	if len(c.known) < mostCodeSenders {
		return
	}
	for from, turn := range c.known {
		if turn.TokensAt(c.now()) >= mostCodesAtOnce {
			delete(c.known, from)
		}
	}
}
