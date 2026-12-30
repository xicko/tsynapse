package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"regexp"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node/straight"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostExpected   = 32
	leavingRetries = 20
	leavingPause   = 100 * time.Millisecond
)

var errInvalidRequest = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

type tailnet interface {
	straight.Tailnet
	HasAddress(ctx context.Context, address netip.Addr) (bool, error)
}

type patience struct {
	unused   time.Duration
	idle     time.Duration
	silent   time.Duration
	body     time.Duration
	answered time.Duration
}

var usualPatience = patience{
	unused:   time.Minute,
	idle:     10 * time.Minute,
	silent:   30 * time.Second,
	body:     straight.RestTimeout,
	answered: time.Minute,
}

type reception struct {
	folder    *folder
	tailnet   tailnet
	port      uint16
	ledger    *ledger
	reporter  *reporter
	announcer *announcer
	onward    *onward
	patience  patience
	logger    *slog.Logger

	life context.Context
	stop context.CancelFunc

	mutex    sync.Mutex
	arrivals map[string]*arrival
	door     *straight.Door
	closed   bool
	group    sync.WaitGroup
}

func (r *reception) expect(ctx context.Context, wanted nodelink.FileExpect) (nodelink.FileExpected, error) {
	if err := r.check(ctx, wanted); err != nil {
		return nodelink.FileExpected{}, err
	}
	expected, err := r.introduce(ctx, wanted)
	for tries := 1; errors.Is(err, errInUse) && tries < leavingRetries && ctx.Err() == nil; tries++ {
		time.Sleep(leavingPause)
		expected, err = r.introduce(ctx, wanted)
	}
	if isRefused(err) {
		return nodelink.FileExpected{}, nodelink.Errorf(nodelink.CodeUnavailable, "the computer cannot take the file: %s", describe(err))
	}
	return expected, err
}

func (r *reception) introduce(ctx context.Context, wanted nodelink.FileExpect) (nodelink.FileExpected, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	if r.closed {
		return nodelink.FileExpected{}, nodelink.Errorf(nodelink.CodeUnavailable, "the computer is stopping")
	}
	expected, err := r.arrivalFor(wanted)
	if err != nil {
		return nodelink.FileExpected{}, err
	}
	port, err := r.openDoor(ctx, wanted.Address)
	if err != nil {
		r.logger.Warn("listen for a file", "address", wanted.Address, "error", err)
		if r.arrivals[expected.id] != expected {
			r.pause(expected)
		}
		return nodelink.FileExpected{}, nodelink.Errorf(nodelink.CodeUnavailable, "the computer cannot listen on its Tailscale address")
	}
	expected.renew()
	r.arrivals[expected.id] = expected
	if expected.users == 0 {
		r.wait(expected)
	}
	return nodelink.FileExpected{
		UploadID:    expected.id,
		Port:        port,
		SenderKey:   expected.senderKey,
		ReceiverKey: expected.receiverKey,
		ExpiresAt:   time.Now().Add(r.patience.unused).UTC(),
		Shelved:     expected.shelf != nil,
	}, nil
}

func (r *reception) openDoor(ctx context.Context, address netip.Addr) (uint16, error) {
	if r.door != nil && r.door.Address.Addr() == address {
		return r.door.Address.Port(), nil
	}
	r.closeDoor()
	opened, err := straight.Open(ctx, netip.AddrPortFrom(address, r.port), receiver{reception: r}.routes(), r.logger)
	if err != nil {
		return 0, err
	}
	r.door = opened
	return opened.Address.Port(), nil
}

func (r *reception) closeDoor() {
	if r.door == nil {
		return
	}
	r.group.Go(r.door.Close())
	r.door = nil
}

func (r *reception) check(ctx context.Context, wanted nodelink.FileExpect) error {
	if wanted.SenderID == "" || wanted.Key == "" || wanted.Name == "" || wanted.SizeBytes < 1 || !sha256Hex.MatchString(wanted.SHA256) {
		return errInvalidRequest
	}
	own, err := r.tailnet.HasAddress(ctx, wanted.Address)
	if err != nil {
		return fmt.Errorf("check the address of this computer: %w", err)
	}
	if !own {
		return nodelink.Errorf(nodelink.CodeUnavailable, "the computer does not have the address %s any more", wanted.Address)
	}
	return nil
}

func (r *reception) arrivalFor(wanted nodelink.FileExpect) (*arrival, error) {
	key := transferKey(wanted.SenderID, wanted.Key)
	for _, known := range r.arrivals {
		if known.key != key {
			continue
		}
		if known.expected.SHA256 != wanted.SHA256 || known.expected.SizeBytes != wanted.SizeBytes {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "this key belongs to another file")
		}
		return known, nil
	}
	if r.unfinishedFrom(wanted.SenderID) >= mostExpected {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the computer expects %d files from this device already", mostExpected)
	}
	created, err := newArrival(key, wanted)
	if err != nil {
		return nil, err
	}
	if r.ledger.has(key, wanted.SHA256) || wanted.SizeBytes <= quicklyRead && r.ledger.isOnShelf(created.transfer(), wanted.Name) {
		created.received.Store(wanted.SizeBytes)
		created.finished.Store(true)
		return created, nil
	}
	if r.ledger.isInUse(key) {
		return nil, errInUse
	}
	if r.ledger.reached(created.transfer()) == 0 {
		return created, r.ledger.makeRoom(created.transfer(), wanted.SizeBytes)
	}
	if r.ledger.mustReread(created.transfer()) {
		r.group.Go(func() { r.reread(created.transfer()) })
		return nil, errInUse
	}
	kept, err := r.ledger.take(r.life, created.transfer())
	if err != nil {
		return nil, err
	}
	created.resume(kept)
	return created, nil
}

func (r *reception) reread(left transfer) {
	kept, err := r.ledger.take(r.life, left)
	if err == nil {
		err = kept.pause()
	}
	if r.life.Err() == nil && !errors.Is(err, errInUse) {
		r.warnUnless(err)
	}
}

func (r *reception) isExpecting() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	for _, known := range r.arrivals {
		if !known.finished.Load() {
			return true
		}
	}
	return false
}

func (r *reception) unfinishedFrom(senderID string) int {
	count := 0
	for _, known := range r.arrivals {
		if known.expected.SenderID == senderID && !known.finished.Load() {
			count++
		}
	}
	return count
}

func (r *reception) enter(id, senderID, senderKey string) (*arrival, string, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	expected, found := r.arrivals[id]
	if !found || !expected.admits(senderID, senderKey) {
		return nil, "", errNotExpected
	}
	expected.users++
	expected.timer.Stop()
	return expected, expected.receiverKey, nil
}

func (r *reception) leave(used *arrival) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	used.users--
	if used.users == 0 && r.arrivals[used.id] == used {
		r.wait(used)
	}
}

func (r *reception) wait(expected *arrival) {
	if expected.timer != nil {
		expected.timer.Stop()
	}
	limit := r.lasts(expected)
	expected.endsAt = time.Now().Add(limit)
	expected.timer = time.AfterFunc(limit, func() { r.expire(expected) })
}

func (r *reception) lasts(expected *arrival) time.Duration {
	switch {
	case expected.finished.Load():
		return r.patience.answered
	case !expected.movedAt.After(expected.expectedAt):
		return r.patience.unused
	default:
		return clock.AwakeUntil(expected.movedAt.Add(r.patience.idle))
	}
}

func (r *reception) moved(used *arrival) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	used.movedAt = time.Now()
}

func (r *reception) expiryOf(used *arrival) time.Time {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return time.Now().Add(r.lasts(used)).UTC()
}

func (r *reception) expire(expected *arrival) {
	r.mutex.Lock()
	due := expected.users == 0 && clock.AwakeUntil(expected.endsAt) <= 0 && r.remove(expected)
	r.mutex.Unlock()
	if due {
		r.pause(expected)
	}
}

func (r *reception) abandon(key string) {
	r.mutex.Lock()
	var abandoned []*arrival
	for _, expected := range r.arrivals {
		if expected.key == key && r.remove(expected) {
			abandoned = append(abandoned, expected)
		}
	}
	r.mutex.Unlock()
	for _, expected := range abandoned {
		r.pause(expected)
	}
}

func (r *reception) forget(expected *arrival) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.remove(expected)
}

func (r *reception) receive(ctx context.Context, expected *arrival, content io.Reader) error {
	before := expected.received.Load()
	err := expected.receive(ctx, r.ledger, content)
	if expected.received.Load() > before {
		r.moved(expected)
	}
	if isRefused(err) {
		expected.close()
		r.forget(expected)
		if expected.part != nil {
			r.warnUnless(expected.part.giveUp(err))
		}
	}
	if err == nil && expected.finished.Load() {
		r.logger.Info("a file arrived", "way", "direct", "sender", expected.expected.SenderID, "bytes", expected.expected.SizeBytes)
		r.announce(expected)
	}
	return err
}

func (r *reception) announce(stored *arrival) {
	if stored.shelf != nil {
		return
	}
	r.onward.add(stored.key, stored.expected.Name, stored.transfer().place, arrived{name: stored.name, senderID: stored.expected.SenderID, senderName: stored.expected.SenderName})
	r.reporter.news.ring()
}

func (r *reception) cancel(expected *arrival) bool {
	if r.forget(expected) {
		r.warnUnless(expected.end((*part).drop))
	}
	return !expected.finished.Load()
}

func (r *reception) remove(expected *arrival) bool {
	if r.arrivals[expected.id] != expected {
		return false
	}
	delete(r.arrivals, expected.id)
	expected.timer.Stop()
	if len(r.arrivals) == 0 {
		r.closeDoor()
	}
	return true
}

func (r *reception) pause(expected *arrival) {
	r.warnUnless(expected.end((*part).pause))
}

func (r *reception) warnUnless(err error) {
	if err != nil {
		r.logger.Warn("put an unfinished file aside", "error", err)
	}
}

func (r *reception) close() {
	r.stop()
	r.mutex.Lock()
	r.closed = true
	left := r.arrivals
	r.arrivals = map[string]*arrival{}
	for _, expected := range left {
		expected.timer.Stop()
	}
	r.closeDoor()
	r.mutex.Unlock()
	for _, expected := range left {
		r.pause(expected)
	}
	r.group.Wait()
}
