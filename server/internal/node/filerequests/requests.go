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

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/repositories"
	"github.com/xicko/tsynapse/server/internal/node/send"
	"github.com/xicko/tsynapse/server/internal/nodelink"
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

	mutex   sync.Mutex
	life    context.Context
	stop    context.CancelFunc
	running int
	taken   map[string]*taken
	untold  []failure
}

type taken struct {
	request  nodelink.FileRequest
	promised nodelink.FilePromised
	endedAt  time.Time
}

type failure struct {
	hub    string
	report nodelink.FileNotSent
}

func New(settings config.Node, logger *slog.Logger) *Requests {
	made := &Requests{
		logger:  logger,
		send:    sendingWith(settings),
		guarded: guardedNow,
		lanes:   semaphore.NewWeighted(atOnce),
		news:    make(chan struct{}, 1),
		taken:   map[string]*taken{},
	}
	made.life, made.stop = context.WithCancel(context.Background())
	return made
}

func sendingWith(settings config.Node) func(ctx context.Context, parcel send.Parcel) error {
	return func(ctx context.Context, parcel send.Parcel) error {
		sender, err := send.New(send.Options{
			Settings: settings,
			Patience: sendPatience,
			Report:   func(send.Progress) {},
			Wait:     func(error) {},
		})
		if err != nil {
			return err
		}
		_, err = sender.Send(ctx, parcel)
		return err
	}
}

func guardedNow() []string {
	if repositories.MayReadAll() {
		return nil
	}
	return repositories.Guarded()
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
	if size > request.LargestBytes {
		promised.TooLarge = true
		return promised, nil
	}
	return r.begin(hub, request, promised)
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
		answers <- answer{size: size, err: explain(err)}
	}()
	select {
	case found := <-answers:
		return found.size, found.err
	case <-ctx.Done():
		return 0, nodelink.Errorf(nodelink.CodeUnavailable, "the disk of this computer answers too slowly")
	}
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

func explain(err error) error {
	if err == nil {
		return nil
	}
	code := nodelink.CodeInvalid
	if errors.Is(err, fs.ErrNotExist) {
		code = nodelink.CodeNotFound
	}
	return nodelink.Errorf(code, "the file cannot be sent, because %s", send.ReasonOf(err))
}

func (r *Requests) begin(hub string, request nodelink.FileRequest, promised nodelink.FilePromised) (nodelink.FilePromised, error) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.forgetOld()
	if known := r.taken[request.Key]; known != nil {
		if known.request.Path != request.Path || known.request.RecipientID != request.RecipientID {
			return nodelink.FilePromised{}, nodelink.Errorf(nodelink.CodeInvalid, "this key belongs to another file")
		}
		return known.promised, nil
	}
	if r.running >= mostRunning {
		return nodelink.FilePromised{}, nodelink.Errorf(nodelink.CodeUnavailable, "this computer still has %d files to send", r.running)
	}
	started := &taken{request: request, promised: promised}
	r.taken[request.Key] = started
	r.running++
	go r.deliver(r.life, hub, started)
	return promised, nil
}

func (r *Requests) forgetOld() {
	for key, known := range r.taken {
		if !known.endedAt.IsZero() && time.Since(known.endedAt) > remembered {
			delete(r.taken, key)
		}
	}
}

func (r *Requests) deliver(life context.Context, hub string, started *taken) {
	err := r.sendInTurn(life, started.request)
	r.mutex.Lock()
	defer r.mutex.Unlock()
	r.running--
	started.endedAt = time.Now()
	if err == nil {
		r.logger.Info("a file that was asked for is sent", "recipient", started.request.RecipientID, "bytes", started.promised.SizeBytes)
		return
	}
	delete(r.taken, started.request.Key)
	if life.Err() != nil {
		return
	}
	reason := send.ReasonOf(err)
	r.logger.Warn("a file that was asked for is not sent", "recipient", started.request.RecipientID, "reason", reason)
	r.untold = append(r.untold, failure{hub: hub, report: nodelink.FileNotSent{
		Name:        started.promised.Name,
		RecipientID: started.request.RecipientID,
		Reason:      reason,
	}})
	select {
	case r.news <- struct{}{}:
	default:
	}
}

func (r *Requests) sendInTurn(ctx context.Context, request nodelink.FileRequest) error {
	if err := r.lanes.Acquire(ctx, 1); err != nil {
		return err
	}
	defer r.lanes.Release(1)
	return r.send(ctx, send.Parcel{
		Path:      request.Path,
		Recipient: send.Recipient{ID: request.RecipientID},
		Keep:      time.Duration(request.KeepSeconds) * time.Second,
		Request:   request.Key,
	})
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
