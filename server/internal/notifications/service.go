package notifications

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/sync/errgroup"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
)

const (
	longestExpiryInterval  = time.Hour
	shortestExpiryInterval = time.Minute
	rememberQueuesFor      = 90 * 24 * time.Hour
)

type Service struct {
	database  *pgxpool.Pool
	queries   *store.Queries
	searches  *store.Queries
	events    events.Publisher
	push      core.Push
	devices   core.Devices
	nodes     core.Nodes
	settings  core.Settings
	audit     core.Audit
	apps      *appDirectory
	aliases   appAliases
	echoes    *echoes
	announcer *announcer
	answers   *answerDesk
	singles   *turns
	batched   *turns
	retention time.Duration

	untilTaken   time.Duration
	untilSettled time.Duration

	logger *slog.Logger
	now    func() time.Time
	tell   core.TellMoment
}

func New(dependencies core.Dependencies) *Service {
	queries := store.New(dependencies.Database)
	aliases := newAppAliases(dependencies.Config.AppAliases)
	echoes := newEchoes(dependencies.Config.NtfyURL, dependencies.Now)
	announcer := newAnnouncer(dependencies.Push, dependencies.Devices, aliases, echoes, dependencies.Logger, dependencies.Now)
	announcer.memory = databaseMemory{queries: queries}
	announcer.summaries = newSummarizer(dependencies, queries, aliases)
	return &Service{
		database:  dependencies.Database,
		queries:   queries,
		searches:  store.New(plannedPerQuery{dependencies.Database}),
		events:    dependencies.Events,
		push:      dependencies.Push,
		devices:   dependencies.Devices,
		nodes:     dependencies.Nodes,
		settings:  dependencies.Settings,
		audit:     dependencies.Audit,
		apps:      newAppDirectory(queries, newPlayStore(), dependencies.Logger, dependencies.Now),
		aliases:   aliases,
		echoes:    echoes,
		announcer: announcer,
		answers:   newAnswerDesk(),
		singles:   newTurns(betweenTurns, mostAtOnce),
		batched:   newTurns(betweenBatched, mostBatchedAtOnce),
		retention: dependencies.Config.NotificationRetention,

		untilTaken:   untilTaken,
		untilSettled: untilSettled,

		logger: dependencies.Logger,
		now:    dependencies.Now,
		tell:   func(core.Moment) {},
	}
}

func (s *Service) Run(ctx context.Context) error {
	if s.retention <= 0 {
		return errors.New("TSYN_NOTIFICATION_RETENTION must be longer than zero")
	}
	defer s.announcer.end()
	defer s.endAnswers()
	group, ctx := errgroup.WithContext(ctx)
	group.Go(func() error {
		s.apps.run(ctx)
		return nil
	})
	group.Go(func() error {
		s.repeat(ctx, min(longestExpiryInterval, max(shortestExpiryInterval, s.retention)), s.expire)
		return nil
	})
	group.Go(func() error {
		s.repeat(ctx, tellInterval, s.tellAboutSilentSenders)
		return nil
	})
	return group.Wait()
}

func (s *Service) repeat(ctx context.Context, interval time.Duration, work func(ctx context.Context) error) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := work(ctx); err != nil && ctx.Err() == nil {
			s.logger.Error("regular work on notifications", "error", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) expire(ctx context.Context) error {
	now := s.now()
	deleted, err := s.queries.ExpireNotifications(ctx, now.Add(-s.retention))
	if err != nil {
		return fmt.Errorf("delete notifications past their retention: %w", err)
	}
	if deleted > 0 {
		s.logger.Info("deleted old notifications", "count", deleted)
	}
	if err := s.forgetUnusedSources(ctx); err != nil {
		return err
	}
	if err := s.queries.ForgetHandedOver(ctx, now.Add(-rememberOutcomesFor)); err != nil {
		return fmt.Errorf("forget the keys of old answers: %w", err)
	}
	if err := s.queries.ForgetRecentNotifications(ctx, now.Add(-resendWindow)); err != nil {
		return fmt.Errorf("forget notifications that may be sent again: %w", err)
	}
	if err := s.queries.ForgetSharers(ctx, now.Add(-rememberSharedFor)); err != nil {
		return fmt.Errorf("forget which devices showed the same: %w", err)
	}
	if err := s.queries.ForgetMirrorQueues(ctx, now.Add(-rememberQueuesFor)); err != nil {
		return fmt.Errorf("forget the queues of devices that are gone: %w", err)
	}
	if err := s.queries.ForgetNotificationSenders(ctx, now.Add(-rememberQueuesFor)); err != nil {
		return fmt.Errorf("forget the state of devices that are gone: %w", err)
	}
	if err := s.queries.ForgetSummaries(ctx, now.Add(-summariesPer)); err != nil {
		return fmt.Errorf("forget earlier summaries: %w", err)
	}
	return nil
}

func (s *Service) forgetUnusedSources(ctx context.Context) error {
	err := pgx.BeginFunc(ctx, s.database, func(transaction pgx.Tx) error {
		queries := s.queries.WithTx(transaction)
		if err := queries.LockNotificationSources(ctx); err != nil {
			return err
		}
		return queries.ForgetUnusedSources(ctx)
	})
	if err != nil {
		return fmt.Errorf("forget the apps of deleted notifications: %w", err)
	}
	return nil
}

type plannedPerQuery struct {
	*pgxpool.Pool
}

func (p plannedPerQuery) Query(ctx context.Context, statement string, arguments ...any) (pgx.Rows, error) {
	return p.Pool.Query(ctx, statement, append([]any{pgx.QueryExecModeCacheDescribe}, arguments...)...)
}
