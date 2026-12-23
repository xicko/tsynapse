package files

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/netip"
	"regexp"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mostExpected = 32

var errInvalidRequest = nodelink.Errorf(nodelink.CodeInvalid, "the request is not valid")

var sha256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

type tailnet interface {
	Resolve(ctx context.Context, remoteAddress string) (identity.Caller, error)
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
	body:     restTimeout,
	answered: time.Minute,
}

type reception struct {
	folder   *folder
	tailnet  tailnet
	port     uint16
	stored   *ledger
	patience patience
	logger   *slog.Logger

	mutex    sync.Mutex
	arrivals map[string]*arrival
	door     *door
	closed   bool
	group    sync.WaitGroup
}

func (r *reception) expect(ctx context.Context, wanted nodelink.FileExpect) (nodelink.FileExpected, error) {
	if err := r.check(ctx, wanted); err != nil {
		return nodelink.FileExpected{}, err
	}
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
		return nodelink.FileExpected{}, nodelink.Errorf(nodelink.CodeUnavailable, "the computer cannot listen on its Tailscale address")
	}
	expected.renewKeys()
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
	}, nil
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
		if r.isEnding(known) {
			return known, known.startOver()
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
	if r.stored.has(key, wanted.SHA256) {
		created.received.Store(wanted.SizeBytes)
		created.finished.Store(true)
		return created, nil
	}
	if err := r.folder.hasRoomFor(wanted.SizeBytes); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the computer cannot take the file: %s", describe(err))
	}
	return created, nil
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

func (r *reception) isEnding(known *arrival) bool {
	return known.users == 0 && !known.finished.Load() && r.lasts(known) < r.patience.unused
}

func (r *reception) lasts(expected *arrival) time.Duration {
	switch {
	case expected.finished.Load():
		return r.patience.answered
	case expected.movedAt.IsZero():
		return r.patience.unused
	default:
		return time.Until(expected.movedAt.Add(r.patience.idle))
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
	due := expected.users == 0 && !time.Now().Before(expected.endsAt) && r.remove(expected)
	r.mutex.Unlock()
	if due {
		r.discard(expected)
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
		r.discard(expected)
	}
}

func (r *reception) forget(expected *arrival) bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.remove(expected)
}

func (r *reception) receive(expected *arrival, content io.Reader) error {
	before := expected.received.Load()
	err := expected.receive(r.folder, content)
	if expected.received.Load() > before {
		r.moved(expected)
	}
	if isRefused(err) {
		expected.close()
		r.forget(expected)
		if err := expected.drop(); err != nil {
			r.logger.Error("discard a file that was refused", "error", err)
		}
	}
	if err == nil && expected.finished.Load() {
		r.stored.add(expected.key, expected.expected.SHA256)
		r.logger.Info("a file arrived", "way", "direct", "sender", expected.expected.SenderID, "bytes", expected.expected.SizeBytes)
	}
	return err
}

func (r *reception) cancel(expected *arrival) bool {
	if r.forget(expected) {
		r.discard(expected)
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

func (r *reception) discard(expected *arrival) {
	if err := expected.discard(); err != nil {
		r.logger.Error("discard an unfinished file", "error", err)
	}
}

func (r *reception) close() {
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
		r.discard(expected)
	}
	r.group.Wait()
}
