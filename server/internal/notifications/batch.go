package notifications

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/notifications/store"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	mostInBatch      = 100
	longestShownAs   = 64
	batchReadTimeout = 20 * time.Second
)

var (
	platforms         = []string{"android", "windows", "macos", "linux"}
	failuresOfOneItem = []string{"22", "23"}
	errNotStorable    = errors.New("the database does not take this notification")
)

type sentItem struct {
	appearance
	sequence int64
	content  NotificationContent
	problem  error
}

type sentBatch struct {
	queueID   uuid.UUID
	sentAt    time.Time
	remaining int
	items     []sentItem
	report    senderReport
}

func (s *Service) mirrorBatch(ctx context.Context, input *MirrorBatchInput) (*core.Output[MirrorBatchResult], error) {
	caller, err := core.RequireSelf(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	queueID, err := uuid.Parse(input.Body.QueueID)
	if err != nil {
		return nil, huma.Error422UnprocessableEntity("the queue has no valid id")
	}
	batch := sentBatch{queueID: queueID, sentAt: input.Body.SentAt, remaining: input.Body.Remaining, report: input.Body.report()}
	for _, item := range input.Body.Items {
		content, problem := item.content()
		batch.items = append(batch.items, sentItem{appearance: item.appearance(), sequence: item.Sequence, content: content, problem: problem})
	}
	result, err := s.settle(ctx, caller, batch)
	if err != nil {
		return nil, huma.Error503ServiceUnavailable("the hub cannot store notifications now, try again later", err)
	}
	return &core.Output[MirrorBatchResult]{Body: result}, nil
}

func (b MirrorBatch) report() senderReport {
	return senderReport{state: b.State, leftOut: b.LeftOut, waitingSince: b.WaitingSince, codesHidden: b.CodesHidden}
}

func (i MirrorBatchItem) appearance() appearance {
	made := appearance{shownAs: storable(i.ShownAs), distinct: i.Distinct, dismissed: i.Dismissed, silent: i.Silent, isUpdate: i.Update, offer: i.offer(), category: shorten.To(storable(i.Category), longestShownAs)}
	if len(made.shownAs) > longestShownAs {
		made.shownAs = ""
	}
	return made
}

func (i MirrorBatchItem) offer() NotificationOffer {
	offer := NotificationOffer{Answerable: i.Answerable}
	for _, button := range i.Buttons {
		title := strings.TrimSpace(storable(button.Title))
		isUsable := title != "" && utf8.RuneCountInString(title) <= longestButton && !allows(offer, title)
		if isUsable && len(offer.Buttons) < mostButtons {
			offer.Buttons = append(offer.Buttons, NotificationButton{Title: title, Harmless: button.Harmless})
		}
	}
	return offer
}

func (i MirrorBatchItem) content() (NotificationContent, error) {
	if !slices.Contains(platforms, i.Platform) {
		return NotificationContent{}, errors.New("the platform is unknown")
	}
	postedAt, err := time.Parse(time.RFC3339, i.PostedAt)
	if err != nil {
		return NotificationContent{}, errors.New("the notification has no valid time")
	}
	return normalized(NotificationContent{
		Platform:     i.Platform,
		AppID:        shorten.To(i.AppID, longestName),
		AppName:      shorten.To(i.AppName, longestName),
		Title:        shorten.To(i.Title, longestLine),
		Body:         shorten.To(i.Body, longestBody),
		Conversation: shorten.To(i.Conversation, longestLine),
		ChannelID:    shorten.To(i.ChannelID, longestName),
		ChannelName:  shorten.To(i.ChannelName, longestName),
		PostedAt:     postedAt,
	})
}

func (s *Service) settle(ctx context.Context, sender identity.Caller, batch sentBatch) (MirrorBatchResult, error) {
	if err := s.announcer.recall(ctx); err != nil {
		return MirrorBatchResult{}, err
	}
	rules, err := s.rulesFor(ctx, sender.DeviceID)
	if err != nil {
		return MirrorBatchResult{}, err
	}
	slices.SortStableFunc(batch.items, func(one, other sentItem) int { return cmp.Compare(one.sequence, other.sequence) })
	judged := make([]MirrorBatchOutcome, 0, len(batch.items))
	for position, item := range batch.items {
		outcome := MirrorBatchOutcome{Sequence: item.sequence, Outcome: outcomeRefused}
		if item.problem == nil {
			outcome.Outcome = s.judge(rules, item.content)
			batch.items[position].collected = s.isOnlyCollected(rules, item.content)
		} else {
			outcome.Reason = item.problem.Error()
		}
		judged = append(judged, outcome)
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
	defer cancel()
	run := settlement{service: s, deviceID: sender.DeviceID, batch: batch, judged: judged, now: s.now(), insert: s.insertTogether}
	err = pgx.BeginFunc(ctx, s.database, run.carryOut(ctx))
	if isAboutOneItem(err) {
		run.insert = s.insertOneByOne
		err = pgx.BeginFunc(ctx, s.database, run.carryOut(ctx))
	}
	if err != nil {
		return MirrorBatchResult{}, fmt.Errorf("store a batch of notifications: %w", err)
	}
	if run.senderChanged {
		s.publishSender(sender.DeviceID)
	}
	s.announce(ctx, arrivals{sender: sender, sentAt: run.now, remaining: batch.remaining, items: run.stored, blocked: run.blocked})
	return run.result, nil
}

type inserter func(ctx context.Context, transaction pgx.Tx, deviceID string, now time.Time, items []incoming) ([]error, error)

type settlement struct {
	service  *Service
	deviceID string
	batch    sentBatch
	judged   []MirrorBatchOutcome
	now      time.Time
	insert   inserter

	result        MirrorBatchResult
	stored        []arrival
	blocked       []NotificationContent
	lastShownAt   time.Time
	senderChanged bool
}

func (r *settlement) carryOut(ctx context.Context) func(transaction pgx.Tx) error {
	return func(transaction pgx.Tx) error {
		queries := r.service.queries.WithTx(transaction)
		r.result = MirrorBatchResult{Results: slices.Clone(r.judged)}
		r.stored, r.blocked, r.lastShownAt, r.senderChanged = nil, nil, time.Time{}, false
		queue, err := queries.OpenMirrorQueue(ctx, store.OpenMirrorQueueParams{
			DeviceID: r.deviceID, QueueID: r.batch.queueID, ReceivedAt: r.now,
		})
		if err != nil {
			return fmt.Errorf("open the queue of a device: %w", err)
		}
		items, positions := r.fresh(queue.LastSequence)
		problems, err := r.insert(ctx, transaction, r.deviceID, r.now, items)
		if err != nil {
			return err
		}
		for index, problem := range problems {
			r.record(positions[index], items[index], problem)
		}
		if err := queries.SettleMirrorQueue(ctx, store.SettleMirrorQueueParams{
			LastSequence: r.result.LastSequence,
			Waiting:      int64(r.batch.remaining),
			LeftOut:      r.batch.report.leftOut,
			DeviceID:     r.deviceID,
			QueueID:      r.batch.queueID,
		}); err != nil {
			return fmt.Errorf("settle the queue of a device: %w", err)
		}
		return r.reportSender(ctx, queries, queue.LeftOut)
	}
}

func (r *settlement) fresh(last int64) (items []incoming, positions []int) {
	for position, item := range r.batch.items {
		if item.sequence <= last {
			r.result.Results[position] = MirrorBatchOutcome{Sequence: item.sequence, Outcome: outcomeDuplicate}
			continue
		}
		last = item.sequence
		postedAt := item.content.PostedAt
		item.content.PostedAt = hubTime(postedAt, r.batch.sentAt, r.now)
		if r.judged[position].Outcome == outcomeBlocked {
			r.blocked = append(r.blocked, item.content)
		}
		if r.judged[position].Outcome != outcomeStored {
			continue
		}
		if item.content.PostedAt.After(r.lastShownAt) {
			r.lastShownAt = item.content.PostedAt
		}
		id := core.OrderedIDAt(item.content.PostedAt, position)
		items = append(items, incoming{appearance: item.appearance, id: &id, content: item.content, postedAt: postedAt})
		positions = append(positions, position)
	}
	r.result.LastSequence = last
	return items, positions
}

func (r *settlement) record(position int, item incoming, problem error) {
	outcome := &r.result.Results[position]
	switch {
	case problem == nil:
		outcome.NotificationID = item.id.String()
		r.stored = append(r.stored, arrival{appearance: item.appearance, id: *item.id, content: item.content})
	case errors.Is(problem, pgx.ErrNoRows):
		outcome.Outcome = outcomeDuplicate
	default:
		outcome.Outcome, outcome.Reason = outcomeRefused, problem.Error()
	}
}

func (s *Service) insertTogether(ctx context.Context, transaction pgx.Tx, deviceID string, now time.Time, items []incoming) ([]error, error) {
	problems := make([]error, len(items))
	var failure error
	s.insert(ctx, s.queries.WithTx(transaction), deviceID, now, items, func(index int, id uuid.UUID, err error) {
		problems[index] = err
		items[index].id = &id
		if failure == nil && err != nil && !errors.Is(err, pgx.ErrNoRows) {
			failure = err
		}
	})
	return problems, failure
}

func (s *Service) insertOneByOne(ctx context.Context, transaction pgx.Tx, deviceID string, now time.Time, items []incoming) ([]error, error) {
	problems := make([]error, len(items))
	refused := 0
	for index := range items {
		err := pgx.BeginFunc(ctx, transaction, func(savepoint pgx.Tx) error {
			alone, err := s.insertTogether(ctx, savepoint, deviceID, now, items[index:index+1])
			problems[index] = alone[0]
			return err
		})
		if isAboutOneItem(err) {
			problems[index] = errNotStorable
			refused++
			continue
		}
		if err != nil {
			return nil, err
		}
	}
	s.logger.Warn("the database refused notifications of a batch", "device", deviceID, "count", refused)
	return problems, nil
}

func isAboutOneItem(err error) bool {
	var answer *pgconn.PgError
	return errors.As(err, &answer) && len(answer.Code) > 2 && slices.Contains(failuresOfOneItem, answer.Code[:2])
}
