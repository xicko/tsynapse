package events

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID   string    `json:"id"`
	Type Type      `json:"type"`
	At   time.Time `json:"at"`
	Data any       `json:"data,omitempty"`
}

type Publisher interface {
	Publish(eventType Type, data any)
}

const subscriberBuffer = 1024

type Subscription struct {
	messages chan []byte
}

func (s *Subscription) Messages() <-chan []byte {
	return s.messages
}

type Stream struct {
	logger         *slog.Logger
	release        string
	hubID          func(ctx context.Context) (string, error)
	heartbeatEvery time.Duration
	mutex          sync.Mutex
	subscribers    map[*Subscription]struct{}
}

func NewStream(release string, logger *slog.Logger) *Stream {
	unknown := func(context.Context) (string, error) { return "", nil }
	return &Stream{release: release, hubID: unknown, logger: logger, heartbeatEvery: usualHeartbeat, subscribers: map[*Subscription]struct{}{}}
}

func (s *Stream) UseHubID(hubID func(ctx context.Context) (string, error)) {
	s.hubID = hubID
}

func (s *Stream) Subscribe() *Subscription {
	subscription := &Subscription{messages: make(chan []byte, subscriberBuffer)}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.subscribers[subscription] = struct{}{}
	return subscription
}

func (s *Stream) Unsubscribe(subscription *Subscription) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.remove(subscription)
}

func (s *Stream) Publish(eventType Type, data any) {
	message, err := encode(eventType, data)
	if err != nil {
		s.logger.Error("encode an event", "type", eventType, "error", err)
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for subscription := range s.subscribers {
		select {
		case subscription.messages <- message:
		default:
			s.remove(subscription)
		}
	}
}

func (s *Stream) remove(subscription *Subscription) {
	if _, found := s.subscribers[subscription]; !found {
		return
	}
	delete(s.subscribers, subscription)
	close(subscription.messages)
}

func encode(eventType Type, data any) ([]byte, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	return json.Marshal(Event{ID: id.String(), Type: eventType, At: time.Now().UTC(), Data: data})
}
