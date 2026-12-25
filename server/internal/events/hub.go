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

type Hub struct {
	logger         *slog.Logger
	release        string
	hubID          func(ctx context.Context) (string, error)
	heartbeatEvery time.Duration
	mutex          sync.Mutex
	subscribers    map[*Subscription]struct{}
}

func NewHub(release string, logger *slog.Logger) *Hub {
	unknown := func(context.Context) (string, error) { return "", nil }
	return &Hub{release: release, hubID: unknown, logger: logger, heartbeatEvery: usualHeartbeat, subscribers: map[*Subscription]struct{}{}}
}

func (h *Hub) UseHubID(hubID func(ctx context.Context) (string, error)) {
	h.hubID = hubID
}

func (h *Hub) Subscribe() *Subscription {
	subscription := &Subscription{messages: make(chan []byte, subscriberBuffer)}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.subscribers[subscription] = struct{}{}
	return subscription
}

func (h *Hub) Unsubscribe(subscription *Subscription) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.remove(subscription)
}

func (h *Hub) Publish(eventType Type, data any) {
	message, err := encode(eventType, data)
	if err != nil {
		h.logger.Error("encode an event", "type", eventType, "error", err)
		return
	}
	h.mutex.Lock()
	defer h.mutex.Unlock()
	for subscription := range h.subscribers {
		select {
		case subscription.messages <- message:
		default:
			h.remove(subscription)
		}
	}
}

func (h *Hub) remove(subscription *Subscription) {
	if _, found := h.subscribers[subscription]; !found {
		return
	}
	delete(h.subscribers, subscription)
	close(subscription.messages)
}

func encode(eventType Type, data any) ([]byte, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	return json.Marshal(Event{ID: id.String(), Type: eventType, At: time.Now().UTC(), Data: data})
}
