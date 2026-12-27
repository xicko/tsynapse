package copies

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"sync/atomic"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/backup"
	"github.com/xicko/tsynapse/server/internal/backuplink"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
)

const (
	lookInterval = time.Hour
	callTimeout  = 15 * time.Second
	firstRetry   = 10 * time.Second
	lastRetry    = 2 * time.Hour
	retryFactor  = 3
	quietRetries = 2
	keptCopies   = 14
	mostReported = 1000
)

type Executor struct {
	settings   config.Node
	logger     *slog.Logger
	folder     func() (string, error)
	firstRetry time.Duration
	news       chan struct{}
	copying    atomic.Bool
	source     *hubSource
	base       string
}

func New(settings config.Node, folder func() (string, error), logger *slog.Logger) *Executor {
	return &Executor{
		settings:   settings,
		logger:     logger.With("capability", backuplink.Capability),
		folder:     folder,
		firstRetry: firstRetry,
		news:       make(chan struct{}, 1),
	}
}

func Folder() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find the settings folder: %w", err)
	}
	return filepath.Join(base, "tsynapse", "backups"), nil
}

func (e *Executor) Capability() nodelink.Capability {
	return backuplink.Capability
}

func (e *Executor) Available(context.Context) error {
	base, err := e.folder()
	if err != nil {
		return err
	}
	requests, err := node.NewHubRequests(e.settings)
	if err != nil {
		return err
	}
	e.base, e.source = base, &hubSource{requests: requests, silent: longestSilence}
	return nil
}

func (e *Executor) Busy() string {
	if e.copying.Load() {
		return "a copy of a backup arrives"
	}
	return ""
}

func (e *Executor) Holds() string {
	return e.Busy()
}

func (e *Executor) Work(node.Asker) []node.Work {
	if what := e.Busy(); what != "" {
		return []node.Work{{What: fmt.Sprintf("%s. It continues afterwards", what)}}
	}
	return nil
}

func (e *Executor) Handlers(node.Caller) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		backuplink.MethodLook: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			poke.Send(e.news)
			return struct{}{}, nil
		},
	}
}

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	keeping := &keeper{executor: e, hub: hub}
	for ctx.Err() == nil {
		wait := keeping.look(ctx)
		select {
		case <-ctx.Done():
		case <-e.news:
			keeping.failures = 0
		case <-time.After(wait):
		}
	}
	return nil
}

type keeper struct {
	executor *Executor
	hub      node.Caller
	failures int
	told     backuplink.Copied
	examined string
}

func (k *keeper) look(ctx context.Context) (wait time.Duration) {
	var newest backuplink.Newest
	err := k.call(ctx, backuplink.MethodNewest, struct{}{}, &newest)
	if nodelink.HasCode(err, nodelink.CodeForbidden) || nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return lookInterval
	}
	if err == nil && newest.Name == "" {
		return lookInterval
	}
	before := k.executor.source.received.Load()
	if err == nil {
		err = k.keep(ctx, newest)
	}
	if ctx.Err() != nil {
		return 0
	}
	if err == nil {
		k.failures = 0
		k.tell(ctx, backuplink.Copied{Name: newest.Name})
		return lookInterval
	}
	if k.executor.source.received.Load() > before {
		k.failures = 0
	}
	k.failures++
	k.executor.logger.Warn("copy a backup of the hub", "error", err)
	k.complain(ctx, newest.Name, err)
	wait = k.executor.firstRetry
	for range k.failures - 1 {
		wait = min(wait*retryFactor, lastRetry)
	}
	return wait
}

func (k *keeper) keep(ctx context.Context, newest backuplink.Newest) (err error) {
	hubID, err := uuid.Parse(newest.HubID)
	if err != nil {
		return fmt.Errorf("read the id of the hub: %w", err)
	}
	vault, err := backup.OpenCopies(k.executor.base, hubID)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, vault.Close()) }()
	now := time.Now()
	if err := k.examine(ctx, vault, now); err != nil {
		return err
	}
	isWhole, err := vault.IsWhole(newest.Name)
	if isWhole || err != nil && !errors.Is(err, backup.ErrDamaged) {
		return err
	}
	k.executor.copying.Store(true)
	defer k.executor.copying.Store(false)
	k.executor.logger.Info("copying a backup of the hub", "name", newest.Name)
	wanted := backup.Kept{Name: newest.Name, Size: newest.Size, CreatedAt: newest.CreatedAt}
	if err := vault.Copy(ctx, k.executor.source, wanted, now); err != nil {
		return err
	}
	k.executor.logger.Info("copied a backup of the hub", "name", newest.Name)
	return vault.Tidy(ctx, keptCopies, newest.Name, now)
}

func (k *keeper) examine(ctx context.Context, vault *backup.Vault, now time.Time) error {
	today := now.Format(time.DateOnly)
	if k.examined == today {
		return nil
	}
	isDue := func(name string) bool { return backup.IsDueThisWeek(name, now) }
	contents, contentsErr := vault.ExamineContents(ctx, isDue)
	backups, backupsErr := vault.ExamineBackups(ctx, now, isDue)
	if err := errors.Join(contentsErr, backupsErr); err != nil {
		return err
	}
	if len(contents)+len(backups) > 0 {
		k.executor.logger.Warn("copies on this computer are damaged and do not count any more", "files", len(contents), "backups", len(backups))
	}
	k.examined = today
	return nil
}

func (k *keeper) complain(ctx context.Context, name string, reason error) {
	copied := backuplink.Copied{Name: name, Problem: reason.Error()}
	var damaged *backup.UnusableError
	switch {
	case errors.As(reason, &damaged):
		copied.Unusable = damaged.Checksums[:min(len(damaged.Checksums), mostReported)]
	case errors.Is(reason, backup.ErrDamaged):
		copied.Unusable = []string{name}
	case k.failures <= quietRetries && !errors.As(reason, new(*backup.NoRoomError)):
		return
	}
	if name != "" {
		k.tell(ctx, copied)
	}
}

func (k *keeper) tell(ctx context.Context, copied backuplink.Copied) {
	if k.told.Name == copied.Name && k.told.Problem == copied.Problem && slices.Equal(k.told.Unusable, copied.Unusable) {
		return
	}
	if err := k.call(ctx, backuplink.MethodCopied, copied, nil); err != nil {
		k.executor.logger.Info("tell the hub about a copy later", "reason", err)
		return
	}
	k.told = copied
}

func (k *keeper) call(ctx context.Context, method string, parameters, result any) error {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	return k.hub.Call(ctx, method, parameters, result)
}
