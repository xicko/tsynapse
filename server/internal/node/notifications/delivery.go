package notifications

import (
	"context"
	"errors"
	"time"

	"tailscale.com/tstime"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	callTimeout  = 15 * time.Second
	batchTimeout = 30 * time.Second

	mostAtOnce   = 30
	betweenTurns = 2 * time.Second

	mostBatchedAtOnce = 5_000
	betweenBatched    = 200 * time.Millisecond
)

var errNothingSettled = errors.New("the hub took none of the notifications")

func (e *Executor) Run(ctx context.Context, hub node.Caller) error {
	e.outbox.linkedTo(node.HubOf(hub))
	e.health.forgetReport()
	deliver, oldHub := e.deliverBatch, false
	delay := firstDelay
	problem := ""
	for e.waitForWork(ctx, oldHub) {
		err := deliver(ctx, hub)
		if err == nil {
			delay, problem = firstDelay, ""
			continue
		}
		if nodelink.HasCode(err, nodelink.CodeUnknownMethod) && !oldHub {
			deliver, oldHub = e.deliverOne, true
			continue
		}
		if ctx.Err() == nil && err.Error() != problem {
			problem = err.Error()
			e.logger.Warn("notifications wait for the hub", "error", err)
		}
		tstime.Sleep(ctx, delay)
		delay = min(delay*2, longestDelay)
	}
	return nil
}

func (e *Executor) waitForWork(ctx context.Context, oldHub bool) bool {
	for ctx.Err() == nil {
		if !e.outbox.isEmpty() || (!oldHub && e.hasNews()) {
			return true
		}
		select {
		case <-ctx.Done():
		case <-e.outbox.added:
		case <-e.health.changed:
		case <-time.After(newsInterval):
		}
	}
	return false
}

func (e *Executor) hasNews() bool {
	return e.health.hasNews(e.outbox.leftOutSoFar())
}

func (e *Executor) deliverBatch(ctx context.Context, hub node.Caller) error {
	batch := e.outbox.batch(e.batchSize.next)
	if len(batch.Items) == 0 && !e.hasNews() {
		return nil
	}
	batch.State = e.health.state()
	if err := e.batched.WaitN(ctx, len(batch.Items)); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, batchTimeout)
	defer cancel()
	batch.SentAt = e.outbox.now().UTC()
	var receipt nodelink.MirrorReceipt
	if err := hub.Call(ctx, nodelink.MethodNotificationsMirrorBatch, batch, &receipt); err != nil {
		return e.afterFailure(batch, err)
	}
	e.health.reports(batch.MirrorReport)
	if len(batch.Items) == 0 {
		return nil
	}
	if receipt.LastSequence < batch.Items[0].Sequence {
		return errNothingSettled
	}
	e.outbox.settle(batch.QueueID, receipt.LastSequence)
	if receipt.Refused > 0 {
		e.logger.Warn("the hub refused notifications", "count", receipt.Refused)
	}
	e.batchSize.worked(len(batch.Items))
	return nil
}

func (e *Executor) afterFailure(batch nodelink.MirrorBatch, reason error) error {
	var refusal *nodelink.Error
	isRefusal := errors.As(reason, &refusal)
	aboutTheContent := isRefusal && (refusal.Code == nodelink.CodeInvalid || refusal.Code == nodelink.CodeInternal)
	switch {
	case len(batch.Items) == 0, isRefusal && !aboutTheContent:
		return reason
	case len(batch.Items) == 1:
		return e.refused(batch, reason)
	case aboutTheContent:
		e.batchSize.takeApart(len(batch.Items))
		return nil
	default:
		e.batchSize.wasTooLarge(len(batch.Items))
		return reason
	}
}

func (e *Executor) deliverOne(ctx context.Context, hub node.Caller) error {
	if err := e.turns.Wait(ctx); err != nil {
		return err
	}
	single := e.outbox.batch(1)
	if len(single.Items) == 0 {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	if err := hub.Call(ctx, nodelink.MethodNotificationsMirror, single.Items[0].Content, nil); err != nil {
		return e.refused(single, err)
	}
	e.outbox.settle(single.QueueID, single.Items[0].Sequence)
	return nil
}

func (e *Executor) refused(single nodelink.MirrorBatch, reason error) error {
	switch {
	case nodelink.HasCode(reason, nodelink.CodeInvalid):
		e.outbox.settle(single.QueueID, single.Items[0].Sequence)
		e.logger.Warn("the hub refused a notification", "error", reason)
		return nil
	case nodelink.HasCode(reason, nodelink.CodeInternal):
		e.outbox.moveBack(single.QueueID, single.Items[0].Sequence)
	}
	return reason
}
