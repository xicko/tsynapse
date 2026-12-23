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

var errNotExpected = errors.New("this computer does not expect this file")

type arrival struct {
	id       string
	key      string
	expected nodelink.FileExpect
	received atomic.Int64
	finished atomic.Bool

	senderKey   string
	receiverKey string
	users       int
	timer       *time.Timer

	mutex     sync.Mutex
	interrupt context.CancelFunc
	gone      bool

	turn chan struct{}
	part *part
}

func newArrival(key string, expected nodelink.FileExpect) (*arrival, error) {
	id, err := uuid.NewV7()
	if err != nil {
		return nil, fmt.Errorf("name an expected file: %w", err)
	}
	return &arrival{id: id.String(), key: key, expected: expected, turn: make(chan struct{}, 1)}, nil
}

func (a *arrival) renewKeys() {
	a.senderKey = rand.Text()
	a.receiverKey = rand.Text()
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
		return ctx, func() {
			cancel()
			<-a.turn
		}, nil
	case <-ctx.Done():
		cancel()
		return nil, nil, ctx.Err()
	}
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

func (a *arrival) discard() error {
	a.close()
	a.turn <- struct{}{}
	defer func() { <-a.turn }()
	return a.drop()
}

func (a *arrival) drop() error {
	if a.part == nil {
		return nil
	}
	return a.part.drop()
}

func (a *arrival) remaining() int64 {
	return a.expected.SizeBytes - a.received.Load()
}

func (a *arrival) receive(folder *folder, content io.Reader) error {
	if a.part == nil {
		begun, err := folder.begin(a.expected.SizeBytes)
		if err != nil {
			return err
		}
		a.part = begun
	}
	err := a.part.copyFrom(content)
	a.received.Store(a.part.received)
	if err != nil || a.remaining() > 0 {
		return err
	}
	if err := a.part.keep(a.expected.Name, a.expected.SHA256); err != nil {
		return err
	}
	a.finished.Store(true)
	return nil
}
