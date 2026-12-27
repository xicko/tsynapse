package jobs

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const stopAction = "job.command.stop"

var (
	errStoppedByHand = errors.New("somebody stopped this run")
	errBroke         = errors.New("the connection broke while the command ran")
	errRunIsOver     = huma.Error409Conflict("this run is over")
)

type printing struct {
	mutex   sync.Mutex
	text    []byte
	leftOut int64
}

func (p *printing) hear(part nodelink.TerminalPart) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.text = append(p.text, part.Text...)
	p.leftOut += part.LeftOut
	if excess := len(p.text) - nodelink.CommandOutputEnd; excess > 0 {
		p.text = append(p.text[:0], p.text[excess:]...)
		p.leftOut += int64(excess)
	}
}

func (p *printing) shown() JobOutput {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return JobOutput{Text: plainText(string(p.text)), LeftOut: p.leftOut}
}

type livePrints struct {
	mutex sync.Mutex
	runs  map[uuid.UUID]*printing
}

func (l *livePrints) begin(runID uuid.UUID) (live *printing, end func()) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	live = &printing{}
	l.runs[runID] = live
	return live, func() {
		l.mutex.Lock()
		defer l.mutex.Unlock()
		delete(l.runs, runID)
	}
}

func (l *livePrints) of(runID uuid.UUID) (live *printing, found bool) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	live, found = l.runs[runID]
	return live, found
}

func (s *Service) askComputer(ctx context.Context, nodeID string, request nodelink.TerminalRun, hear func(nodelink.TerminalPart)) (ran nodelink.TerminalRan, err error) {
	stream, err := s.dependencies.Nodes.Open(ctx, nodeID, nodelink.MethodTerminalRun, request)
	if err != nil {
		return ran, err
	}
	defer stream.Close()
	hear(nodelink.TerminalPart{})
	for {
		var part nodelink.TerminalPart
		if stream.Receive(ctx, &part) != nil {
			break
		}
		hear(part)
	}
	if err = stream.Result(ctx, &ran); errors.Is(err, nodelink.ErrDisconnected) {
		return ran, errBroke
	}
	return ran, err
}

func (s *Service) stopRun(ctx context.Context, input *OutputInput) (*core.Empty, error) {
	if _, err := personOf(ctx); err != nil {
		return nil, err
	}
	job, err := s.find(ctx, input.JobID)
	if err != nil {
		return nil, err
	}
	run, err := s.queries.GetOpenRun(ctx, job.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("read the run that shall stop: %w", err)
	}
	if err != nil || job.Kind != kindCommand || run.ID.String() != input.RunID {
		return nil, errRunIsOver
	}
	s.noteCommand(ctx, stopAction, job.ID)
	isOff, err := s.endWait(ctx, s.queries, job.ID, run.ID, statusSkipped, takenOff)
	if err != nil {
		return nil, err
	}
	s.active.cancel(job.ID, errStoppedByHand)
	if isOff {
		s.dependencies.Push.Withdraw(endKey(job.ID))
		s.publish(job.ID)
	}
	return nil, nil
}
