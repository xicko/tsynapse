package push

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/netip"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/push/store"
	"github.com/xicko/tsynapse/server/internal/webaddress"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	queueSize    = 256
	yieldingSize = 128
	usefulFor    = 24 * time.Hour
)

var (
	errQueueFull = errors.New("the push queue is full")
	errStopped   = errors.New("push messages are no longer accepted")
	errPushedOut = errors.New("newer messages needed its place")
	errExpired   = errors.New("it is no longer useful")
)

type message struct {
	core.Message
	id       string
	attempts int
	language wording.Language
}

func (m message) title() string {
	return m.Title.In(m.language)
}

func (m message) body() string {
	return m.Body.In(m.language)
}

func (m message) isShown() bool {
	return !slices.Contains([]core.Category{core.CategoryWithdrawal, core.CategoryNudge, core.CategoryAgentsAtWork, core.CategoryBeforeUnlock}, m.Category)
}

func (m message) isForLostPhones() bool {
	return m.Category == core.CategoryRing || m.Category == core.CategoryWithdrawal || isAbout(m, core.NudgeLock)
}

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	pace         pace
	fcmAddress   string
	arrived      chan struct{}
	ledger       *ledger
	outcomes     *outcomes
	follow       follower
	opened       func(ctx context.Context, keys []string) error
	fcm          atomic.Pointer[fcmSender]
	bark         atomic.Pointer[barkSender]
	isRefused    func(netip.Addr) bool
	keysProblem  error
	withdrawing  sync.Mutex
	mutex        sync.Mutex
	waiting      line
	withdrawn    []string
	needless     []needlessCopy
	cleared      []string
	nudged       []nudge
	stopped      bool
}

func New(dependencies core.Dependencies) *Service {
	credentials, err := findCredentials(dependencies.Config)
	if err != nil {
		dependencies.Logger.Error("push messages do not reach phones over Firebase", "error", err)
	}
	dependencies.Config.FCMCredentialsFile = credentials
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		pace:         defaultPace,
		fcmAddress:   fcmAddress,
		arrived:      make(chan struct{}, 1),
		ledger:       newLedger(dependencies.Now),
		outcomes:     &outcomes{},
		follow:       nobodyFollows,
		opened:       nobodyCounts,
		isRefused:    webaddress.IsRefused,
		keysProblem:  err,
	}
}

func (s *Service) UseDevices(devices core.Devices) {
	s.dependencies.Devices = devices
}

func (s *Service) Send(ctx context.Context, outgoing core.Message) error {
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("name a push message: %w", err)
	}
	outgoing.Title = outgoing.Title.Changed(func(_ wording.Language, title string) string { return shortened(title, titleLimit) })
	outgoing.Body = outgoing.Body.Changed(func(spoken wording.Language, body string) string {
		return shortened(body, textLimit-encodedLength(outgoing.Title.In(spoken)))
	})
	outgoing.Data = maps.Clone(outgoing.Data)
	if outgoing.Key == "" {
		outgoing.Key = id.String()
	}
	if outgoing.ExpiresAt.IsZero() {
		outgoing.ExpiresAt = s.dependencies.Now().Add(usefulFor)
		if !outgoing.EndsAt.IsZero() && outgoing.EndsAt.Before(outgoing.ExpiresAt) {
			outgoing.ExpiresAt = outgoing.EndsAt
		}
	}
	isAnnounced := (outgoing.OnlyPushed || outgoing.OnComputers && !outgoing.GivesWay) && s.announce(ctx, id, outgoing)
	if !outgoing.RingsAnyway && s.isSeenAtADesk(ctx, outgoing, isAnnounced) {
		outgoing.Quiet, outgoing.Urgent = true, false
	}

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return errStopped
	}
	if outgoing.OnlyIfUnread && s.ledger.isWithdrawn(outgoing.Key) {
		return nil
	}
	s.ledger.expect(outgoing.Key, id.String(), outgoing.Shows, outgoing.Data[approvalData] != "")
	pushedOut, accepted := s.waiting.add(message{Message: outgoing, id: id.String()})
	for _, left := range pushedOut {
		logDropped(s.dependencies.Logger, target{}, left, errPushedOut)
	}
	if !accepted {
		return errQueueFull
	}
	poke.Send(s.arrived)
	return nil
}

func (s *Service) Run(ctx context.Context) error {
	work, abort := context.WithCancel(context.WithoutCancel(ctx))
	defer abort()
	courier, err := s.newCourier(work, ctx.Done())
	if err != nil {
		return err
	}
	accepting, refuse := context.WithCancel(work)
	defer refuse()
	stopWatching := context.AfterFunc(ctx, func() {
		time.AfterFunc(s.pace.lastOrders, refuse)
		if tstime.Sleep(work, s.pace.drain) {
			abort()
		}
	})
	defer stopWatching()

	s.goOn(work, courier)
	waitsForStore := false
	for accepting.Err() == nil {
		courier.withdraw(work, s.takeWithdrawn())
		courier.withdrawFrom(s.takeNeedless())
		courier.clear(s.takeCleared())
		courier.nudge(s.takeNudged())
		next, found := s.next()
		if !found {
			select {
			case <-s.arrived:
			case <-accepting.Done():
			}
			continue
		}
		err := courier.dispatch(work, next)
		if err != nil {
			if !waitsForStore {
				s.dependencies.Logger.Warn("push messages wait for the database", "error", err)
			}
			s.putBack(next)
			tstime.Sleep(accepting, s.pace.storeDelay)
		}
		waitsForStore = err != nil
	}
	s.stop()
	courier.withdraw(work, s.takeWithdrawn())
	courier.withdrawFrom(s.takeNeedless())
	courier.clear(s.takeCleared())
	courier.nudge(s.takeNudged())
	for next, found := s.next(); found; next, found = s.next() {
		if err := s.dispatchInTime(work, courier, next); err != nil {
			courier.leave(everyone, next, err)
		}
	}
	courier.withdrawals.gatherer.End()
	courier.endNudges()
	courier.beforeUnlock.gatherer.End()
	courier.lanes.wait()
	s.keep(ctx, courier.left)
	return nil
}

func (s *Service) dispatchInTime(work context.Context, courier *courier, outgoing message) error {
	for {
		err := courier.dispatch(work, outgoing)
		if err == nil {
			return nil
		}
		if !tstime.Sleep(work, s.pace.storeDelay) {
			return err
		}
	}
}

func (s *Service) next() (message, bool) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	next, expired, found := s.waiting.take(s.dependencies.Now())
	for _, late := range expired {
		logDropped(s.dependencies.Logger, target{}, late, errExpired)
	}
	return next, found
}

func (s *Service) putBack(tried message) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.waiting.putBack(tried, false)
}

func (s *Service) stop() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.stopped = true
}

func (s *Service) configured() bool {
	settings := s.dependencies.Config
	return settings.FCMCredentialsFile != "" || (settings.NtfyURL != "" && settings.NtfyTopic != "")
}

func (s *Service) newCourier(work context.Context, stopping <-chan struct{}) (*courier, error) {
	settings := s.dependencies.Config
	client := newClient(s.pace.timeout)
	links := newPages(s.dependencies.Tailnet, settings.Listen)
	made := newCourier(work, s.queries, s.dependencies.Logger, s.dependencies.Now, s.pace, s.ledger, stopping)
	made.outcomes = s.outcomes
	made.follow = s.follow
	made.devices = s.dependencies.Devices
	made.settings = s.dependencies.Settings
	made.bark = openBark(s.isRefused, s.pace.timeout, links)
	s.bark.Store(made.bark)
	if settings.FCMCredentialsFile != "" {
		sender, err := openFCM(work, client, s.fcmAddress, settings.FCMCredentialsFile)
		if err != nil {
			return nil, fmt.Errorf("read TSYN_FCM_CREDENTIALS_FILE: %w", err)
		}
		made.fcm = sender
		s.fcm.Store(sender)
	}
	if settings.NtfyURL != "" || settings.NtfyTopic != "" {
		sender, err := openNtfy(client, settings.NtfyURL, settings.NtfyTopic, settings.NtfyToken, links)
		if err != nil {
			return nil, err
		}
		made.ntfy = sender
		made.mirrored = mirroredShare(settings.NtfyMirrored)
	}
	return made, nil
}
