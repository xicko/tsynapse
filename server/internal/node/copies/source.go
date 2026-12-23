package copies

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/node"
)

const longestSilence = 45 * time.Second

var errSilent = errors.New("the hub sent nothing for too long")

type hubSource struct {
	requests *node.HubRequests
	silent   time.Duration
	received atomic.Int64
}

func (s *hubSource) Backup(ctx context.Context, name string, offset int64) (io.ReadCloser, int64, error) {
	return s.rest(ctx, offset, "backups", name, "content")
}

func (s *hubSource) Content(ctx context.Context, checksum string, offset int64) (io.ReadCloser, int64, error) {
	return s.rest(ctx, offset, "backup-contents", checksum)
}

func (s *hubSource) rest(ctx context.Context, offset int64, path ...string) (io.ReadCloser, int64, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	response, err := s.requests.Rest(ctx, offset, path...)
	if err != nil {
		cancel(nil)
		return nil, 0, err
	}
	switch response.StatusCode {
	case http.StatusOK:
		silence := time.AfterFunc(s.silent, func() { cancel(errSilent) })
		return &download{ctx: ctx, body: response.Body, source: s, silence: silence, cancel: cancel}, response.ContentLength, nil
	case http.StatusNotFound, http.StatusRequestedRangeNotSatisfiable:
		err = backup.ErrGone
	default:
		err = fmt.Errorf("the hub answered with %d", response.StatusCode)
	}
	cancel(nil)
	return nil, 0, errors.Join(err, response.Body.Close())
}

type download struct {
	ctx     context.Context
	body    io.ReadCloser
	source  *hubSource
	silence *time.Timer
	cancel  context.CancelCauseFunc
}

func (d *download) Read(target []byte) (int, error) {
	count, err := d.body.Read(target)
	if count > 0 {
		d.silence.Reset(d.source.silent)
		d.source.received.Add(int64(count))
	}
	if err != nil && d.ctx.Err() != nil {
		err = context.Cause(d.ctx)
	}
	return count, err
}

func (d *download) Close() error {
	d.silence.Stop()
	d.cancel(nil)
	return d.body.Close()
}
