package push

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/google/uuid"
	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/gathering"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

const (
	withdrawnKey  = "withdrawn"
	wholeSinceKey = "wholeSince"

	longestWithdrawal   = 5 * time.Minute
	withdrawalsAtOnce   = 10
	betweenWithdrawals  = 4 * time.Minute
	withdrawalUsefulFor = rememberSentFor
	withdrawnSeparator  = " "
)

var mirroredKeys = []string{"notification:", "catch-up:"}

type withdrawals struct {
	ledger   *ledger
	settle   time.Duration
	now      func() time.Time
	gatherer *gathering.Gatherer[struct{}]

	mutex sync.Mutex
	paces map[string]*rate.Limiter
}

func newWithdrawals(ledger *ledger, settle time.Duration, now func() time.Time, send func(deviceID string, outgoing message)) *withdrawals {
	made := &withdrawals{ledger: ledger, settle: settle, now: now, paces: map[string]*rate.Limiter{}}
	made.gatherer = gathering.New(gathering.Pace{Longest: longestWithdrawal}, func(deviceID string, _ *struct{}) {
		made.paceOf(deviceID).AllowN(made.now(), 1)
		if outgoing, isNeeded := made.compose(deviceID); isNeeded {
			send(deviceID, outgoing)
		}
	})
	return made
}

func (w *withdrawals) from(deviceID string, keys []string) {
	w.ledger.take(deviceID, keys)
	w.gatherer.Add(deviceID, func(*struct{}) time.Duration {
		missing := 1 - w.paceOf(deviceID).TokensAt(w.now())
		return max(w.settle, time.Duration(missing*float64(betweenWithdrawals)))
	})
}

func (w *withdrawals) compose(deviceID string) (message, bool) {
	keys, since := w.ledger.takenFrom(deviceID)
	id, err := uuid.NewV7()
	if err != nil || len(keys) == 0 {
		return message{}, false
	}
	return message{id: id.String(), Message: core.Message{
		Category:  core.CategoryWithdrawal,
		Key:       string(core.CategoryWithdrawal),
		GivesWay:  true,
		ExpiresAt: w.now().Add(withdrawalUsefulFor),
		Data:      map[string]string{withdrawnKey: strings.Join(keys, withdrawnSeparator), wholeSinceKey: strconv.FormatInt(since.UnixMilli(), 10)},
	}}, true
}

func (w *withdrawals) paceOf(deviceID string) *rate.Limiter {
	w.mutex.Lock()
	defer w.mutex.Unlock()
	if w.paces[deviceID] == nil {
		w.paces[deviceID] = rate.NewLimiter(rate.Every(betweenWithdrawals), withdrawalsAtOnce)
	}
	return w.paces[deviceID]
}

func (s *Service) Withdraw(keys ...string) {
	over, unknown := s.ledger.finish(keys)
	s.takeBack(slices.Concat(over, unknown), keys)
}

func (s *Service) WithdrawItems(items ...string) {
	over, _ := s.ledger.finish(items)
	s.takeBack(over, items)
}

func (s *Service) takeBack(keys, items []string) {
	keys = usable(keys)
	s.withdrawOnComputers(usable(slices.Concat(keys, items, s.ledger.itemsOf(keys))))
	if len(keys) == 0 {
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return
	}
	s.ledger.withdraw(keys)
	s.waiting.remove(keys)
	s.withdrawn = append(s.withdrawn, keys...)
	poke.Send(s.arrived)
}

func usable(keys []string) []string {
	seen := map[string]bool{"": true}
	return slices.DeleteFunc(slices.Clone(keys), func(key string) bool {
		isLeftOut := seen[key] || strings.ContainsFunc(key, unicode.IsControl) || strings.Contains(key, withdrawnSeparator)
		seen[key] = true
		return isLeftOut
	})
}

func (s *Service) takeWithdrawn() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	keys := s.withdrawn
	s.withdrawn = nil
	return keys
}

func (c *courier) withdraw(ctx context.Context, keys []string) {
	holders, unknown := c.withdrawals.ledger.holdersOf(keys)
	if len(unknown) > 0 {
		registered, err := c.listTokens(ctx, store.ListPushTokensParams{Providers: c.providers()})
		if err != nil {
			c.logger.Warn("some push messages stay on the phones after they were answered", "count", len(unknown), "error", err)
		}
		for _, row := range registered {
			holder := target{provider: row.Provider, deviceID: row.DeviceID}
			holders[holder] = append(holders[holder], mayBeOn(row, unknown)...)
		}
	}
	for holder, held := range holders {
		c.takeOff(holder, held)
	}
}

func (c *courier) takeOff(holder target, held []string) {
	switch holder.provider {
	case providerFCM:
		c.withdrawals.from(holder.deviceID, held)
		c.beforeUnlock.tookBack(holder.deviceID)
	case providerBark:
		c.takeOffBark(holder, held)
	}
}

func mayBeOn(row store.ListPushTokensRow, keys []string) []string {
	switch {
	case row.Provider == providerBark && !row.Mirrored:
		return slices.DeleteFunc(slices.Clone(keys), isMirrored)
	case row.Provider == providerBark, row.Accepts == acceptsData:
		return keys
	default:
		return nil
	}
}

func isMirrored(key string) bool {
	return slices.ContainsFunc(mirroredKeys, func(start string) bool { return strings.HasPrefix(key, start) })
}
