package filerequests

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/semaphore"

	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	atOnce       = 2
	mostRunning  = 100
	remembered   = time.Hour
	sendPatience = 10 * time.Minute
)

type Requests struct {
	logger  *slog.Logger
	send    func(ctx context.Context, parcel send.Parcel) error
	guarded func() []string
	lanes   *semaphore.Weighted
	news    chan struct{}
	report  string

	mutex   sync.Mutex
	life    context.Context
	stop    context.CancelFunc
	running int
	taken   map[string]*taken
	untold  []failure
}

type taken struct {
	key      string
	parcel   send.Parcel
	promised nodelink.FilePromised
	endedAt  time.Time
}

type failure struct {
	hub    string
	report nodelink.FileNotSent
}

func New(settings config.Node, logger *slog.Logger, report string) *Requests {
	made := &Requests{
		logger:  logger,
		send:    sendingWith(settings, logger),
		guarded: repositories.Protected,
		lanes:   semaphore.NewWeighted(atOnce),
		news:    make(chan struct{}, 1),
		report:  report,
		taken:   map[string]*taken{},
	}
	made.life, made.stop = context.WithCancel(context.Background())
	return made
}

func sendingWith(settings config.Node, logger *slog.Logger) func(ctx context.Context, parcel send.Parcel) error {
	return func(ctx context.Context, parcel send.Parcel) error {
		sender, err := send.New(send.Options{
			Settings: settings,
			Patience: sendPatience,
			Report:   func(send.Progress) {},
			Wait:     func(error) {},
			Logger:   logger,
		})
		if err != nil {
			return err
		}
		_, err = sender.Send(ctx, parcel)
		return err
	}
}

func (r *Requests) Take(ctx context.Context, hub string, body json.RawMessage) (nodelink.FilePromised, error) {
	var request nodelink.FileRequest
	if err := json.Unmarshal(body, &request); err != nil || request.Key == "" || !filepath.IsAbs(request.Path) || request.KeepSeconds < 0 {
		return nodelink.FilePromised{}, nodelink.Errorf(nodelink.CodeInvalid, "the request for a file is not valid")
	}
	promised := nodelink.FilePromised{Name: filepath.Base(request.Path)}
	size, err := r.look(ctx, request.Path)
	if err != nil {
		return nodelink.FilePromised{}, err
	}
	promised.SizeBytes = size
	if request.OnlyHarmless && isPrivate(request.Path) {
		promised.IsPrivate = true
		return promised, nil
	}
	if size > request.LargestBytes {
		promised.TooLarge = true
		return promised, nil
	}
	return r.Give(hub, request.Key, send.Parcel{
		Path:      request.Path,
		Recipient: send.Recipient{ID: request.RecipientID},
		Keep:      time.Duration(request.KeepSeconds) * time.Second,
		Request:   request.Key,
	}, promised)
}

func (r *Requests) look(ctx context.Context, path string) (int64, error) {
	type answer struct {
		size int64
		err  error
	}
	answers := make(chan answer, 1)
	go func() {
		if err := r.refuseGuarded(path); err != nil {
			answers <- answer{err: err}
			return
		}
		size, err := send.Look(path)
		answers <- answer{size: size, err: Explain(err)}
	}()
	select {
	case found := <-answers:
		return found.size, found.err
	case <-ctx.Done():
		return 0, nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")
	}
}

func isPrivate(path string) bool {
	real, err := filepath.EvalSymlinks(path)
	return err != nil || private.IsPrivate(real)
}

func (r *Requests) refuseGuarded(path string) error {
	guarded := r.guarded()
	if len(guarded) == 0 {
		return nil
	}
	target := filepath.Clean(path)
	if !isGuarded(guarded, target) {
		if resolved, err := filepath.EvalSymlinks(target); err == nil {
			target = resolved
		}
	}
	if isGuarded(guarded, target) {
		return nodelink.Errorf(nodelink.CodeInvalid, "macOS protects this folder. Allow full disk access for tsyn in the settings of that Mac first")
	}
	return nil
}

func isGuarded(guarded []string, path string) bool {
	return slices.ContainsFunc(guarded, func(folder string) bool {
		return strings.HasPrefix(strings.ToLower(path), strings.ToLower(folder)+string(filepath.Separator))
	})
}

func Explain(err error) error {
	if err == nil {
		return nil
	}
	code := nodelink.CodeInvalid
	if errors.Is(err, fs.ErrNotExist) {
		code = nodelink.CodeNotFound
	}
	return nodelink.Errorf(code, "the file cannot be sent, because %s", send.ReasonOf(err))
}

func (r *Requests) Give(hub, key string, parcel send.Parcel, promised nodelink.FilePromised) (nodelink.FilePromised, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.forgetOld()
	if known := r.taken[key]; known != nil {
		if known.parcel.Path != parcel.Path || known.parcel.Recipient.ID != parcel.Recipient.ID {
			return nodelink.FilePromised{}, nodelink.Errorf(nodelink.CodeInvalid, "this key belongs to another file")
		}
		return known.promised, nil
	}
	if r.running >= mostRunning {
		return nodelink.FilePromised{}, nodelink.Errorf(nodelink.CodeUnavailable, "this computer still has %d files to send", r.running)
	}
	started := &taken{key: key, parcel: parcel, promised: promised}
	r.taken[key] = started
	r.running++
	go r.deliver(r.life, hub, started)
	return promised, nil
}

func (r *Requests) forgetOld() {
	for key, known := range r.taken {
		if !known.endedAt.IsZero() && clock.Since(known.endedAt) > remembered {
			delete(r.taken, key)
		}
	}
}

func (r *Requests) deliver(life context.Context, hub string, started *taken) {
	err := r.sendInTurn(life, started.parcel)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.running--
	started.endedAt = time.Now()
	if err == nil {
		r.logger.Info("a file that was asked for is sent", "recipient", started.parcel.Recipient.ID, "bytes", started.promised.SizeBytes)
		return
	}
	delete(r.taken, started.key)
	if life.Err() != nil {
		return
	}
	reason := send.ReasonOf(err)
	r.logger.Warn("a file that was asked for is not sent", "recipient", started.parcel.Recipient.ID, "reason", reason)
	r.untold = append(r.untold, failure{hub: hub, report: nodelink.FileNotSent{
		Name:        started.promised.Name,
		RecipientID: started.parcel.Recipient.ID,
		Reason:      reason,
	}})
	poke.Send(r.news)
}

func (r *Requests) sendInTurn(ctx context.Context, parcel send.Parcel) error {
	if err := r.lanes.Acquire(ctx, 1); err != nil {
		return err
	}
	defer r.lanes.Release(1)
	return r.send(ctx, parcel)
}

func (r *Requests) IsRunning() bool {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	return r.running > 0
}

func (r *Requests) StopAll() {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.stop()
	r.life, r.stop = context.WithCancel(context.Background())
	r.untold = nil
}
