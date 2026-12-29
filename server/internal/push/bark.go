package push

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/webaddress"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	providerBark = "bark"

	barkUrgent = "timeSensitive"
	barkNormal = "active"
	barkQuiet  = "passive"
	barkDelete = "1"

	barkUnknown   = "UNKNOWN_DEVICE"
	barkTooLarge  = "PayloadTooLarge"
	barkElsewhere = "NOT_BARK"

	barkNoToken      = "failed to get device token"
	barkAppleRefused = "push failed: "
	barkTextLimit    = 3000
	barkTitleLimit   = 800
	barkPassword     = http.StatusTeapot
	escapedSize      = 6
)

var (
	appleGone   = []string{"Unregistered", "BadDeviceToken"}
	appleReason = regexp.MustCompile(`^[A-Za-z]{1,40}$`)
)

type barkSender struct {
	client *http.Client
	pages  *pages
}

type barkMessage struct {
	DeviceKey string `json:"device_key"`
	ID        string `json:"id"`
	Delete    string `json:"delete,omitempty"`
	Title     string `json:"title,omitempty"`
	Body      string `json:"body,omitempty"`
	Level     string `json:"level,omitempty"`
	Group     string `json:"group,omitempty"`
	URL       string `json:"url,omitempty"`
	TTL       int64  `json:"ttl,omitempty"`
	Copy      string `json:"copy,omitempty"`
}

type barkAnswer struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func openBark(isRefused func(netip.Addr) bool, timeout time.Duration, pages *pages) *barkSender {
	client := newClient(timeout)
	client.Transport = webaddress.NewTransport(isRefused)
	return &barkSender{client: client, pages: pages}
}

func barkOn(deviceID string) string {
	return providerBark + ":" + deviceID
}

func isUnknownToBark(err error) bool {
	var failed *failure
	return errors.As(err, &failed) && failed.code == barkUnknown
}

func (b *barkSender) message(ctx context.Context, key string, outgoing message, now time.Time) barkMessage {
	made := barkMessage{DeviceKey: key, ID: shortKey(outgoing.Key)}
	if !outgoing.isShown() {
		made.Delete = barkDelete
		return made
	}
	made.Title = shortenedBy(sizeAtApple, outgoing.title(), barkTitleLimit)
	left := barkTextLimit
	for _, character := range made.Title {
		left -= sizeAtApple(character)
	}
	made.Body = shortenedBy(sizeAtApple, outgoing.body(), left)
	made.Level = levelOf(outgoing)
	made.Group = groupOf(outgoing, made.Title)
	made.URL = b.pages.linkTo(ctx, outgoing.Message)
	made.Copy = outgoing.Data["code"]
	made.TTL = int64(max(outgoing.ExpiresAt.Sub(now), time.Second) / time.Second)
	return made
}

func groupOf(outgoing message, title string) string {
	_, isForOne := outgoing.Data["chatWith"]
	switch {
	case outgoing.Bundle == "":
		return groupNameOf(outgoing.Category).In(outgoing.language)
	case outgoing.Category == core.CategoryNote && !isForOne:
		return wording.Say("Everyone").In(outgoing.language)
	default:
		return title
	}
}

func groupNameOf(category core.Category) wording.Text {
	switch category {
	case core.CategoryAgents, core.CategoryAgentsAtWork, core.CategoryMorning:
		return wording.Say("Agents")
	case core.CategoryComputers, core.CategoryDevices, core.CategoryRing:
		return wording.Say("Devices")
	case core.CategoryFiles:
		return wording.Say("Files")
	case core.CategoryJobs, core.CategoryRules:
		return wording.Say("Schedules")
	case core.CategoryNote:
		return wording.Say("Chat")
	case core.CategoryNotification:
		return wording.Say("Notifications")
	case core.CategoryBeforeUnlock, core.CategoryBroadcast, core.CategoryCommands, core.CategoryConsents, core.CategoryHubBack, core.CategoryNudge, core.CategoryPage, core.CategoryProblems, core.CategoryTest, core.CategoryWithdrawal:
		return wording.AsIs("tsynapse")
	}
	return wording.AsIs("tsynapse")
}

func levelOf(outgoing message) string {
	switch {
	case outgoing.Urgent:
		return barkUrgent
	case outgoing.Quiet:
		return barkQuiet
	default:
		return barkNormal
	}
}

func sizeAtApple(character rune) int {
	if strings.ContainsRune("<>&\u2028\u2029", character) {
		return escapedSize
	}
	return encodedSize(character)
}

func (b *barkSender) send(ctx context.Context, server string, made barkMessage) error {
	received, err := post(ctx, b.client, server+"/push", "", made)
	if err != nil {
		return &failure{provider: providerBark, cause: err}
	}
	var said barkAnswer
	_ = json.Unmarshal(received.body, &said)
	if received.accepted() && said.Code == http.StatusOK {
		return nil
	}
	failed := &failure{provider: providerBark, status: received.status, retryAfter: received.retryAfter}
	reason, isFromApple := strings.CutPrefix(said.Message, barkAppleRefused)
	switch {
	case strings.HasPrefix(said.Message, barkNoToken), isFromApple && slices.Contains(appleGone, reason):
		failed.status, failed.code = http.StatusGone, barkUnknown
	case isFromApple && reason == barkTooLarge:
		failed.status, failed.code = http.StatusRequestEntityTooLarge, reason
	case isFromApple && appleReason.MatchString(reason):
		failed.code = reason
	case received.status == barkPassword:
		failed.status = http.StatusUnauthorized
	case said.Code == 0 && (received.accepted() || received.status == http.StatusNotFound):
		failed.code = barkElsewhere
	}
	return failed
}

func (c *courier) sendToBark(ctx context.Context, deviceID string, outgoing message) error {
	current, err := c.listTokens(ctx, store.ListPushTokensParams{Providers: []string{providerBark}, OnlyDeviceID: deviceID, AlsoWithoutAccess: outgoing.isForLostPhones()})
	if err != nil {
		return &failure{provider: providerStore, cause: err}
	}
	if len(current) == 0 {
		return errNoToken
	}
	err = c.bark.send(ctx, current[0].Address, c.bark.message(ctx, current[0].Token, outgoing, c.now()))
	c.outcomes.noteBark(deviceID, err, c.now())
	return err
}

func (c *courier) takeOffBark(holder target, keys []string) {
	for _, key := range keys {
		id, err := uuid.NewV7()
		if err != nil {
			c.logger.Warn("a push message stays on an iPhone after it was answered", "device", holder.deviceID, "error", err)
			continue
		}
		c.enqueue(holder, message{id: id.String(), Message: core.Message{
			Category:  core.CategoryWithdrawal,
			Key:       key,
			GivesWay:  true,
			ExpiresAt: c.now().Add(withdrawalUsefulFor),
		}})
	}
}
