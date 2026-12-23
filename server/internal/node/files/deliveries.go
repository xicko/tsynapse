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
	"time"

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
	content   contentSource
	silent    time.Duration
	setbacks  map[string]setback
	logger    *slog.Logger

	fileID string
	part   *part
}

func (d *deliveries) collect(ctx context.Context, hub node.Caller) {
	offered := map[string]bool{}
	for last, more := "", true; more; {
		waiting, err := listWaiting(ctx, hub, last)
		if err != nil {
			if ctx.Err() == nil && !nodelink.HasCode(err, nodelink.CodeForbidden) {
				d.logger.Warn("ask the hub for files", "error", err)
			}
			return
		}
		for _, file := range waiting.Items {
			if ctx.Err() != nil {
				return
			}
			d.deliver(ctx, hub, file)
			last = file.FileID
			offered[last] = true
		}
		more = waiting.More && len(waiting.Items) > 0
	}
	d.forgetExcept(offered)
}

func (d *deliveries) forgetExcept(offered map[string]bool) {
	if !offered[d.fileID] {
		d.drop()
	}
	maps.DeleteFunc(d.setbacks, func(fileID string, _ setback) bool { return !offered[fileID] })
}

func listWaiting(ctx context.Context, hub node.Caller, last string) (nodelink.WaitingFiles, error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	var waiting nodelink.WaitingFiles
	err := hub.Call(ctx, nodelink.MethodFilesWaiting, nodelink.FilesAfter{FileID: last}, &waiting)
	return waiting, err
}

func (d *deliveries) deliver(ctx context.Context, hub node.Caller, file nodelink.WaitingFile) {
	if time.Now().Before(d.setbacks[file.FileID].until) {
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
	direct := transferKey(file.SenderID, file.Key)
	d.reception.abandon(direct)
	stored := d.reception.stored
	if stored.has(direct, file.SHA256) || stored.has(transferKey(hubSource, file.FileID), file.SHA256) {
		return nil
	}
	if err := d.download(ctx, file); err != nil {
		if isRefused(err) || errors.Is(err, errGone) {
			d.giveUpOn(file)
		}
		return err
	}
	if err := d.part.keep(file.Name, file.SHA256); err != nil {
		d.giveUpOn(file)
		return err
	}
	d.part = nil
	stored.add(transferKey(hubSource, file.FileID), file.SHA256)
	d.logger.Info("a file arrived", "way", "hub", "sender", file.SenderID, "bytes", file.SizeBytes)
	return nil
}

func (d *deliveries) giveUpOn(file nodelink.WaitingFile) {
	if d.part != nil && d.part.received > 0 {
		delay := min(max(2*d.setbacks[file.FileID].delay, shortestSetback), longestSetback)
		d.setbacks[file.FileID] = setback{delay: delay, until: time.Now().Add(delay)}
	}
	d.drop()
}

func (d *deliveries) download(ctx context.Context, file nodelink.WaitingFile) error {
	if d.part == nil || d.fileID != file.FileID {
		d.drop()
		begun, err := d.reception.folder.begin(file.SizeBytes)
		if err != nil {
			return err
		}
		d.fileID, d.part = file.FileID, begun
	}
	failures := 0
	for d.part.received < file.SizeBytes {
		before := d.part.received
		err := d.fetchRest(ctx, file)
		if ctx.Err() != nil || isRefused(err) || errors.Is(err, errGone) {
			return err
		}
		if d.part.received > before {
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

func (d *deliveries) fetchRest(ctx context.Context, file nodelink.WaitingFile) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	offset := d.part.received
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
	return d.part.copyFrom(noisyReader{body: rest, heard: func() { silence.Reset(d.silent) }})
}

func (d *deliveries) drop() {
	if d.part == nil {
		return
	}
	if err := d.part.drop(); err != nil {
		d.logger.Error("discard an unfinished file", "error", err)
	}
	d.part = nil
}

func (d *deliveries) close() {
	d.drop()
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
