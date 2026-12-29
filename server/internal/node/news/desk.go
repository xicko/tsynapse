package news

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	gathering     = 500 * time.Millisecond
	betweenRounds = 5 * time.Second
	firstRest     = 5 * time.Second
	longestRest   = time.Minute
)

type rest struct {
	length time.Duration
	until  time.Time
}

type desk struct {
	read     func(ctx context.Context, topics []topic) (pieces []piece, failed []topic)
	show     func(message Message) error
	passedOn func(message told)
	remember func()
	language func(ctx context.Context) wording.Language
	board    *board
	broken   error

	wake    chan struct{}
	hurries chan struct{}
	mutex   sync.Mutex
	unread  map[topic]bool
	resting map[topic]rest
}

func newDesk(read func(context.Context, []topic) ([]piece, []topic), show func(Message) error) *desk {
	return &desk{read: read, show: show, passedOn: func(told) {}, remember: func() {}, language: func(context.Context) wording.Language { return wording.English }, board: newBoard(), wake: make(chan struct{}, 1), hurries: make(chan struct{}, 1), unread: map[topic]bool{}, resting: map[topic]rest{}}
}

func (d *desk) receive(event events.Type) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	if event == events.Ready {
		for _, topic := range topics {
			d.unread[topic] = true
		}
		clear(d.resting)
		d.ring()
		return
	}
	if about, known := topicsOf[event]; known {
		for _, topic := range about {
			d.unread[topic] = true
		}
		time.AfterFunc(gathering, d.ring)
	}
}

func (d *desk) hurry() {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	d.unread[notifications] = true
	delete(d.resting, notifications)
	d.ring()
	poke.Send(d.hurries)
}

func (d *desk) ring() {
	poke.Send(d.wake)
}

func (d *desk) take() []topic {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	now := time.Now()
	var taken []topic
	for _, topic := range topics {
		if d.unread[topic] && !now.Before(d.resting[topic].until) {
			delete(d.unread, topic)
			taken = append(taken, topic)
		}
	}
	return taken
}

func (d *desk) putBack(asked, failed []topic) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	now := time.Now()
	for _, topic := range asked {
		if !slices.Contains(failed, topic) {
			delete(d.resting, topic)
			continue
		}
		length := min(max(2*d.resting[topic].length, firstRest), longestRest)
		d.resting[topic] = rest{length: length, until: now.Add(length)}
		d.unread[topic] = true
		time.AfterFunc(length, d.ring)
	}
}

func (d *desk) run(ctx context.Context) error {
	for {
		if err := wait(ctx, d.wake); err != nil {
			return err
		}
		asked := d.take()
		if len(asked) == 0 {
			continue
		}
		spoken := wording.ForReader(ctx, d.language(ctx))
		pieces, failed := d.read(spoken, asked)
		if d.broken != nil {
			return d.broken
		}
		if err := d.tell(digest(spoken, d.board.joinChats(d.board.stillNew(pieces)))); err != nil {
			d.broken = fmt.Errorf("pass on what is new: %w", err)
			return d.broken
		}
		d.remember()
		d.putBack(asked, failed)
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(betweenRounds):
		case <-d.hurries:
		}
	}
}

func (d *desk) tell(messages []told) error {
	for _, message := range messages {
		d.board.put(message.Name, message.marks, message.lines...)
		if err := d.show(message.Message); err != nil {
			return err
		}
		d.passedOn(message)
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
