package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostAttempts    = 5
	restBetween     = 2 * time.Second
	shortestSetback = 15 * time.Minute
	longestSetback  = 24 * time.Hour
	hubSource       = "hub"
)

var (
	errGone     = errors.New("the hub does not have the file any more")
	errNoRange  = errors.New("the hub did not continue at the asked offset")
	errNoAnswer = errors.New("the hub did not send the file")
)

type contentSource interface {
	FileContent(ctx context.Context, fileID string, offset int64) (*http.Response, error)
}

type setback struct {
	delay time.Duration
	until time.Time
}

type deliveries struct {
	reception *reception
	ledger    *ledger
	announcer *announcer
	content   contentSource
	silent    time.Duration
	logger    *slog.Logger

	mutex    sync.Mutex
	setbacks map[string]setback
}

func transferOf(file nodelink.WaitingFile) transfer {
	stored := transferKey(hubSource, file.FileID)
	wanted := transfer{
		key:       stored,
		storedAs:  stored,
		sum:       file.SHA256,
		sizeBytes: file.SizeBytes,
		place:     placementOf(file.SenderID, file.Group, file.Folder),
	}
	if file.Key != "" {
		wanted.key = transferKey(file.SenderID, file.Key)
	}
	return wanted
}

func (d *deliveries) forgetExcept(offered []nodelink.WaitingFile, askedAt time.Time) {
	keys, files := map[string]bool{}, map[string]bool{}
	for _, file := range offered {
		keys[transferOf(file).key] = true
		files[file.FileID] = true
	}
	d.ledger.sweep(askedAt)
	d.ledger.discardExcept(keys, askedAt)
	d.mutex.Lock()
	defer d.mutex.Unlock()
	maps.DeleteFunc(d.setbacks, func(fileID string, _ setback) bool { return !files[fileID] })
}

func (d *deliveries) mustWait(fileID string) bool {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	return clock.Until(d.setbacks[fileID].until) > 0
}

func (d *deliveries) setBack(fileID string) {
	d.mutex.Lock()
	defer d.mutex.Unlock()
	delay := min(max(2*d.setbacks[fileID].delay, shortestSetback), longestSetback)
	d.setbacks[fileID] = setback{delay: delay, until: time.Now().Add(delay)}
}

func (d *deliveries) deliver(ctx context.Context, hub node.Caller, file nodelink.WaitingFile) {
	if d.mustWait(file.FileID) {
		return
	}
	err := d.fetch(ctx, file)
	if errors.Is(err, errGone) || ctx.Err() != nil {
		return
	}
	delivered := nodelink.FileDelivered{FileID: file.FileID}
	if err != nil {
		d.logger.Warn("take a file from the hub", "file", file.FileID, "error", err)
		if !isRefused(err) {
			return
		}
		delivered.Problem = describe(err)
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	if err := hub.Call(ctx, nodelink.MethodFilesDelivered, delivered, nil); err != nil {
		d.logger.Warn("tell the hub about a file", "file", file.FileID, "error", err)
	}
}

func (d *deliveries) fetch(ctx context.Context, file nodelink.WaitingFile) error {
	wanted := transferOf(file)
	d.reception.abandon(wanted.key)
	if d.ledger.has(wanted.key, wanted.sum) || d.ledger.has(wanted.storedAs, wanted.sum) {
		return nil
	}
	name, resumed, err := d.take(ctx, file, wanted)
	if resumed && errors.Is(err, errDamaged) {
		d.logger.Warn("start a file again, because what was left of it is damaged", "file", file.FileID)
		name, _, err = d.take(ctx, file, wanted)
	}
	if err == nil {
		d.logger.Info("a file arrived", "way", "hub", "sender", file.SenderID, "bytes", file.SizeBytes)
		d.announcer.addFile(d.ledger, wanted.place, arrived{name: name, senderID: file.SenderID, senderName: file.SenderName})
	}
	return err
}

func (d *deliveries) take(ctx context.Context, file nodelink.WaitingFile, wanted transfer) (name string, resumed bool, err error) {
	taken, err := d.ledger.take(ctx, wanted)
	if err != nil {
		return "", false, err
	}
	resumed = taken.received > 0
	if err = d.download(ctx, taken, file); err == nil {
		name, err = taken.keep(file.Name)
	}
	if err == nil {
		return name, resumed, nil
	}
	finish := taken.pause
	if isRefused(err) || errors.Is(err, errGone) {
		finish = func() error { return taken.giveUp(err) }
		if taken.received > 0 && (!resumed || !errors.Is(err, errDamaged)) {
			d.setBack(file.FileID)
		}
	}
	if problem := finish(); problem != nil {
		d.logger.Warn("put an unfinished file aside", "file", file.FileID, "error", problem)
	}
	return "", resumed, err
}

func (d *deliveries) download(ctx context.Context, taken *part, file nodelink.WaitingFile) error {
	failures := 0
	for taken.received < file.SizeBytes {
		before := taken.received
		err := d.fetchRest(ctx, taken, file)
		if ctx.Err() != nil || isRefused(err) || errors.Is(err, errGone) {
			return err
		}
		if taken.received > before {
			failures = 0
			continue
		}
		failures++
		if failures == mostAttempts {
			return errors.Join(errNoAnswer, err)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(restBetween):
		}
	}
	return nil
}

func (d *deliveries) fetchRest(ctx context.Context, taken *part, file nodelink.WaitingFile) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	offset := taken.received
	response, err := d.content.FileContent(ctx, file.FileID, offset)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return errGone
	}
	expected := fmt.Sprintf("bytes %d-%d/%d", offset, file.SizeBytes-1, file.SizeBytes)
	if response.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("%w: status %d", errNoRange, response.StatusCode)
	}
	if !strings.EqualFold(response.Header.Get("Content-Range"), expected) {
		return errNoRange
	}
	silence := time.AfterFunc(d.silent, cancel)
	defer silence.Stop()
	rest := io.LimitReader(response.Body, file.SizeBytes-offset)
	return taken.copyFrom(noisyReader{body: rest, heard: func() { silence.Reset(d.silent) }})
}

type noisyReader struct {
	body  io.Reader
	heard func()
}

func (r noisyReader) Read(target []byte) (int, error) {
	count, err := r.body.Read(target)
	if count > 0 {
		r.heard()
	}
	return count, err
}
