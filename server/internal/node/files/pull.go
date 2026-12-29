package files

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"tailscale.com/tstime"
)

const (
	mostAttempts = 5
	restBetween  = 2 * time.Second
)

var (
	errGone     = errors.New("the hub does not have the file any more")
	errNoRange  = errors.New("the hub did not continue at the asked offset")
	errNoAnswer = errors.New("the hub did not send the file")
)

type contentSource interface {
	FileContent(ctx context.Context, fileID string, offset int64) (*http.Response, error)
}

type puller struct {
	ledger  *ledger
	content contentSource
	silent  time.Duration
	logger  *slog.Logger
}

type pulled struct {
	name     string
	received int64
	resumed  bool
}

func (p *puller) pull(ctx context.Context, fileID, name string, wanted transfer, tell func(received int64)) (pulled, error) {
	got, err := p.take(ctx, fileID, name, wanted, tell)
	if got.resumed && errors.Is(err, errDamaged) {
		p.logger.Warn("start a file again, because what was left of it is damaged", "file", fileID)
		got, err = p.take(ctx, fileID, name, wanted, tell)
	}
	return got, err
}

func (p *puller) take(ctx context.Context, fileID, name string, wanted transfer, tell func(received int64)) (pulled, error) {
	taken, err := p.ledger.take(ctx, wanted)
	if err != nil {
		return pulled{}, err
	}
	got := pulled{resumed: taken.received > 0}
	taken.tell = tell
	tell(taken.received)
	if err = p.download(ctx, taken, fileID); err == nil {
		got.name, err = taken.keep(name)
	}
	got.received = taken.received
	if err == nil {
		return got, nil
	}
	finish := taken.pause
	if isRefused(err) || errors.Is(err, errGone) {
		finish = func() error { return taken.giveUp(err) }
	}
	if problem := finish(); problem != nil {
		p.logger.Warn("put an unfinished file aside", "file", fileID, "error", problem)
	}
	return got, err
}

func (p *puller) download(ctx context.Context, taken *part, fileID string) error {
	failures := 0
	for taken.received < taken.sizeBytes {
		before := taken.received
		err := p.fetchRest(ctx, taken, fileID)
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
		if !tstime.Sleep(ctx, restBetween) {
			return ctx.Err()
		}
	}
	return nil
}

func (p *puller) fetchRest(ctx context.Context, taken *part, fileID string) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	offset := taken.received
	response, err := p.content.FileContent(ctx, fileID, offset)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusNotFound {
		return errGone
	}
	expected := fmt.Sprintf("bytes %d-%d/%d", offset, taken.sizeBytes-1, taken.sizeBytes)
	if response.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("%w: status %d", errNoRange, response.StatusCode)
	}
	if !strings.EqualFold(response.Header.Get("Content-Range"), expected) {
		return errNoRange
	}
	silence := time.AfterFunc(p.silent, cancel)
	defer silence.Stop()
	rest := io.LimitReader(response.Body, taken.sizeBytes-offset)
	return taken.copyFrom(noisyReader{body: rest, heard: func() { silence.Reset(p.silent) }})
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
