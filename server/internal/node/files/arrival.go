package files

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"io"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var (
	errNotExpected = errors.New("this computer does not expect this file")
	errElsewhere   = errors.New("the file continues at another offset")
)

type arrival struct {
	id       string
	key      string
	expected nodelink.FileExpect
	shelf    *shelf
	received atomic.Int64
	finished atomic.Bool

	senderKey   string
	receiverKey string
	users       int
	timer       *time.Timer
	expectedAt  time.Time
	movedAt     time.Time
	endsAt      time.Time

	mutex     sync.Mutex
	interrupt context.CancelFunc
	gone      bool

	turn chan struct{}
	part *part
	name string
}

func newArrival(key string, expected nodelink.FileExpect) (*arrival, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("name an expected file: %w", err)
	}
	return &arrival{id: id.String(), key: key, expected: expected, shelf: shelfOf(expected, time.Now()), turn: make(chan struct{}, 1)}, nil
}

func (a *arrival) transfer() transfer {
	return transfer{
		key:       a.key,
		storedAs:  a.key,
		sum:       a.expected.SHA256,
		sizeBytes: a.expected.SizeBytes,
		place:     placementOf(a.expected.SenderID, a.expected.Group, a.expected.Folder),
		shelf:     a.shelf,
		direct: &nodelink.FileReceived{
			SenderID:  a.expected.SenderID,
			Key:       a.expected.Key,
			Name:      a.expected.Name,
			SizeBytes: a.expected.SizeBytes,
			Group:     a.expected.Group,
		},
	}
}

func (a *arrival) renew() {
	a.senderKey = rand.Text()
	a.receiverKey = rand.Text()
	a.expectedAt = time.Now()
}

func (a *arrival) admits(senderID, senderKey string) bool {
	sameKey := subtle.ConstantTimeCompare([]byte(a.senderKey), []byte(senderKey)) == 1
	return sameKey && a.expected.SenderID == senderID
}

func (a *arrival) take(ctx context.Context) (context.Context, func(), error) {
	ctx, cancel := context.WithCancel(ctx)
	if !a.interruptFor(cancel) {
		cancel()
		return nil, nil, errNotExpected
	}
	select {
	case a.turn <- struct{}{}:
	case <-ctx.Done():
		cancel()
		return nil, nil, ctx.Err()
	}
	release := func() {
		cancel()
		<-a.turn
	}
	if err := ctx.Err(); err != nil {
		release()
		return nil, nil, err
	}
	return ctx, release, nil
}

func (a *arrival) interruptFor(newer context.CancelFunc) bool {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	if a.gone {
		return false
	}
	if a.interrupt != nil {
		a.interrupt()
	}
	a.interrupt = newer
	return true
}

func (a *arrival) close() {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	a.gone = true
	if a.interrupt != nil {
		a.interrupt()
	}
}

func (a *arrival) end(finish func(*part) error) error {
	a.close()
	a.turn <- struct{}{}
	defer func() { <-a.turn }()
	if a.part == nil {
		return nil
	}
	return finish(a.part)
}

func (a *arrival) resume(kept *part) {
	a.part = kept
	a.received.Store(kept.received)
}

func (a *arrival) remaining() int64 {
	return a.expected.SizeBytes - a.received.Load()
}

func (a *arrival) receive(ctx context.Context, stored *ledger, content io.Reader) error {
	if a.part == nil {
		begun, err := stored.take(ctx, a.transfer())
		if err != nil {
			return err
		}
		a.resume(begun)
		if begun.received > 0 {
			return errElsewhere
		}
	}
	err := a.part.copyFrom(content)
	if isRefused(err) || a.part.received < a.expected.SizeBytes {
		a.received.Store(a.part.received)
		return err
	}
	given, err := a.part.keep(a.expected.Name)
	if err != nil {
		return err
	}
	a.name = given
	a.finished.Store(true)
	a.received.Store(a.expected.SizeBytes)
	return nil
}
