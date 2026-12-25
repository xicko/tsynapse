package agent

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	loadPace     = 10 * time.Second
	loadPatience = 5 * time.Second
)

func (e *Executor) load(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, loadPatience)
	defer cancel()
	reading, err := e.meter.Read(ctx, e.trees())
	if err != nil {
		e.logger.Warn("what agents take cannot be measured", "error", err)
		return nil, nodelink.Errorf(nodelink.CodeInternal, "this computer does not tell how busy it is")
	}
	answer := nodelink.AgentLoad{
		Processors:  reading.Computer.Processors,
		OverMillis:  reading.Over.Milliseconds(),
		Busy:        reading.Busy,
		Memory:      reading.Computer.Memory,
		MemoryInUse: reading.Computer.MemoryInUse,
		Sessions:    make([]nodelink.AgentSessionLoad, 0, len(reading.Shares)),
		Limit:       e.limit.state(ctx),
		Heavy:       e.heavyWork(),
	}
	for sessionID, share := range reading.Shares {
		answer.Sessions = append(answer.Sessions, nodelink.AgentSessionLoad{
			SessionID: sessionID, Processor: share.Processor, Memory: share.Memory, Processes: share.Processes,
		})
	}
	slices.SortFunc(answer.Sessions, func(a, b nodelink.AgentSessionLoad) int { return strings.Compare(a.SessionID, b.SessionID) })
	return answer, nil
}

func (e *Executor) trees() map[string]*processes.Tree {
	trees := map[string]*processes.Tree{}
	for _, running := range e.running() {
		if tree := running.tree(); tree != nil {
			trees[running.id] = tree
		}
	}
	return trees
}

func (s *session) tree() *processes.Tree {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.process == nil {
		return nil
	}
	return s.process.tree
}

func (e *Executor) keepMeasuring(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(loadPace):
		}
		trees := e.trees()
		if len(trees) == 0 {
			continue
		}
		if _, err := e.meter.Read(ctx, trees); err != nil && ctx.Err() == nil {
			e.logger.Debug("what agents take was not measured", "error", err)
		}
	}
}
