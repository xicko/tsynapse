package push

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/xicko/tsynapse/server/internal/push/store"
)

const (
	providerStore = "the database"
	storeTimeout  = 5 * time.Second
)

var (
	errLaneFull = errors.New("too many messages are waiting for this target")
	errNoToken  = errors.New("the device no longer takes push messages")
)

type courier struct {
	fcm      *fcmSender
	ntfy     *ntfySender
	queries  *store.Queries
	logger   *slog.Logger
	now      func() time.Time
	pace     pace
	stopping <-chan struct{}
	lanes    *lanes
}

func (c *courier) dispatch(ctx context.Context, outgoing message) {
	if c.ntfy != nil {
		c.enqueue(ctx, target{provider: providerNtfy}, outgoing, func() error {
			return c.ntfy.send(ctx, outgoing)
		})
	}
	if c.fcm == nil {
		return
	}
	registered, err := c.listTokens(ctx, store.ListPushTokensParams{Provider: providerFCM, ExcludedDeviceID: outgoing.ExcludeDeviceID})
	if err != nil {
		c.drop(target{provider: providerFCM}, outgoing, 0, err)
		return
	}
	for _, row := range registered {
		device := target{provider: providerFCM, deviceID: row.DeviceID}
		c.enqueue(ctx, device, outgoing, func() error {
			return c.sendToDevice(ctx, device.deviceID, outgoing)
		})
	}
}

func (c *courier) listTokens(ctx context.Context, wanted store.ListPushTokensParams) ([]store.ListPushTokensRow, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	tokens, err := c.queries.ListPushTokens(ctx, wanted)
	if err != nil {
		return nil, fmt.Errorf("list push tokens: %w", err)
	}
	return tokens, nil
}

func (c *courier) sendToDevice(ctx context.Context, deviceID string, outgoing message) error {
	current, err := c.listTokens(ctx, store.ListPushTokensParams{Provider: providerFCM, OnlyDeviceID: deviceID})
	if err != nil {
		return &failure{provider: providerStore, cause: err}
	}
	if len(current) == 0 {
		return errNoToken
	}
	token := current[0].Token
	err = c.fcm.send(ctx, token, outgoing)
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

func (c *courier) forgetToken(ctx context.Context, token string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, storeTimeout)
	defer cancel()
	deleted, err := c.queries.ForgetPushToken(ctx, store.ForgetPushTokenParams{Provider: providerFCM, Token: token})
	if err != nil {
		return false, fmt.Errorf("forget an expired push token: %w", err)
	}
	return deleted > 0, nil
}

func (c *courier) enqueue(ctx context.Context, key target, outgoing message, send func() error) {
	added := c.lanes.add(key, func() { c.deliver(ctx, key, outgoing, send) })
	if !added {
		c.drop(key, outgoing, 0, errLaneFull)
	}
}

func (c *courier) deliver(ctx context.Context, key target, outgoing message, send func() error) {
	for attempt := 1; ; attempt++ {
		err := send()
		if err == nil {
			return
		}
		delay, again := c.pace.next(attempt, err, c.now())
		if !again || !c.pause(ctx, delay) {
			c.drop(key, outgoing, attempt, err)
			return
		}
	}
}

func (c *courier) pause(ctx context.Context, delay time.Duration) bool {
	due := time.Now().Add(delay)
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return true
	case <-c.stopping:
	}
	if time.Until(due) > c.pace.drain {
		return false
	}
	select {
	case <-timer.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func (c *courier) drop(key target, outgoing message, attempts int, err error) {
	c.logger.Warn("dropped a push message",
		"provider", key.provider,
		"device", key.deviceID,
		"message", outgoing.id,
		"category", outgoing.Category,
		"attempts", attempts,
		"error", err,
	)
}
