package push

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

const queueSize = 256

var (
	errQueueFull = errors.New("the push queue is full")
	errStopped   = errors.New("push messages are no longer accepted")
)

type message struct {
	core.Message
	id string
}

type Service struct {
	dependencies core.Dependencies
	queries      *store.Queries
	pace         pace
	fcmAddress   string
	queue        chan message
	mutex        sync.Mutex
	stopped      bool
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		queries:      store.New(dependencies.Database),
		pace:         defaultPace,
		fcmAddress:   fcmAddress,
		queue:        make(chan message, queueSize),
	}
}

func (s *Service) Send(_ context.Context, outgoing core.Message) error {
	if !s.configured() {
		return nil
	}
	id, err := uuid.NewV7()
	if err != nil {
		return fmt.Errorf("name a push message: %w", err)
	}
	outgoing.Title = shortened(outgoing.Title, titleLimit)
	outgoing.Body = shortened(outgoing.Body, textLimit-encodedLength(outgoing.Title))
	outgoing.Data = maps.Clone(outgoing.Data)

	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.stopped {
		return errStopped
	}
	select {
	case s.queue <- message{Message: outgoing, id: id.String()}:
		return nil
	default:
		return errQueueFull
	}
}

func (s *Service) Run(ctx context.Context) error {
	work, abort := context.WithCancel(context.WithoutCancel(ctx))
	defer abort()
	courier, err := s.newCourier(work, ctx.Done())
	if err != nil {
		return err
	}
	if !s.configured() {
		return nil
	}
	stopWatching := context.AfterFunc(ctx, func() {
		select {
		case <-time.After(s.pace.drain):
			abort()
		case <-work.Done():
		}
	})
	defer stopWatching()

	for ctx.Err() == nil {
		select {
		case next := <-s.queue:
			courier.dispatch(work, next)
		case <-ctx.Done():
		}
	}
	for _, next := range s.stop() {
		courier.dispatch(work, next)
	}
	courier.lanes.wait()
	return nil
}

func (s *Service) stop() []message {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.stopped = true
	remaining := make([]message, 0, len(s.queue))
	for len(s.queue) > 0 {
		remaining = append(remaining, <-s.queue)
	}
	return remaining
}

func (s *Service) configured() bool {
	settings := s.dependencies.Config
	return settings.FCMCredentialsFile != "" || (settings.NtfyURL != "" && settings.NtfyTopic != "")
}

func (s *Service) newCourier(work context.Context, stopping <-chan struct{}) (*courier, error) {
	settings := s.dependencies.Config
	client := newClient(s.pace.timeout)
	made := &courier{
		queries:  s.queries,
		logger:   s.dependencies.Logger,
		now:      s.dependencies.Now,
		pace:     s.pace,
		stopping: stopping,
		lanes:    newLanes(queueSize),
	}
	if settings.FCMCredentialsFile != "" {
		sender, err := openFCM(work, client, s.fcmAddress, settings.FCMCredentialsFile)
		if err != nil {
			return nil, fmt.Errorf("read TSYN_FCM_CREDENTIALS_FILE: %w", err)
		}
		made.fcm = sender
	}
	if settings.NtfyURL != "" || settings.NtfyTopic != "" {
		sender, err := openNtfy(client, settings.NtfyURL, settings.NtfyTopic, settings.NtfyToken)
		if err != nil {
			return nil, err
		}
		made.ntfy = sender
	}
	return made, nil
}
