package news

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
)

const (
	gathering   = 500 * time.Millisecond
	firstRest   = 5 * time.Second
	longestRest = time.Minute
	mostAtOnce  = 3
)

type desk struct {
	read   func(ctx context.Context, topics []topic) (messages []Message, failed []topic)
	show   func(message Message) error
	broken error

	wake   chan struct{}
	mutex  sync.Mutex
	unread map[topic]bool
}

func newDesk(read func(context.Context, []topic) ([]Message, []topic), show func(Message) error) *desk {
	return &desk{read: read, show: show, wake: make(chan struct{}, 1), unread: map[topic]bool{}}
}

func (d *desk) receive(event events.Type) {
	if event == events.Ready {
		d.ask(0, topics...)
		return
	}
	if about, known := topicOf[event]; known {
		d.ask(gathering, about)
	}
}

func (d *desk) ask(delay time.Duration, about ...topic) {
	d.mutex.Lock()
	for _, topic := range about {
		d.unread[topic] = true
	}
	d.mutex.Unlock()
	if delay == 0 {
		d.ring()
		return
	}
	time.AfterFunc(delay, d.ring)
}

func (d *desk) ring() {
	select {
	case d.wake <- struct{}{}:
	default:
	}
}

func (d *desk) take() []topic {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	var taken []topic
	for _, topic := range topics {
		if d.unread[topic] {
			taken = append(taken, topic)
		}
	}
	clear(d.unread)
	return taken
}

func (d *desk) run(ctx context.Context) error {
	rest := firstRest
	for {
		if err := wait(ctx, d.wake); err != nil {
			return err
		}
		asked := d.take()
		if len(asked) == 0 {
			continue
		}
		messages, failed := d.read(ctx, asked)
		if err := d.tell(messages); err != nil {
			d.broken = fmt.Errorf("pass on what is new: %w", err)
			return d.broken
		}
		if len(failed) == 0 {
			rest = firstRest
		}
		if err := wait(ctx, time.After(rest)); err != nil {
			return err
		}
		if len(failed) > 0 {
			rest = min(rest*2, longestRest)
			d.ask(0, failed...)
		}
	}
}

func (d *desk) tell(messages []Message) error {
	if len(messages) > mostAtOnce {
		messages = []Message{{Title: "tsynapse", Body: fmt.Sprintf("%d new messages from your devices", len(messages))}}
	}
	for _, message := range messages {
		if err := d.show(message); err != nil {
			return err
		}
	}
	return nil
}

func wait[T any](ctx context.Context, signal <-chan T) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-signal:
		return nil
	}
}
