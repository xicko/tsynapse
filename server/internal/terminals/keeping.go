package terminals

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/poke"
	"github.com/xicko/tsynapse/server/internal/terminals/store"
)

const (
	storeTimeout = 5 * time.Second
	closeTimeout = 15 * time.Second
)

func (s *Service) LinkHandlers(nodeID string) map[string]nodelink.Handler {
	return map[string]nodelink.Handler{
		nodelink.MethodTerminalSync: s.compareWith(nodeID, toComputers),
		nodelink.MethodADBSync:      s.compareWith(nodeID, toPhones),
	}
}

func (s *Service) compareWith(nodeID string, by way) nodelink.Handler {
	return func(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
		var report nodelink.TerminalSync
		if err := json.Unmarshal(body, &report); err != nil {
			return nil, nodelink.Errorf(nodelink.CodeInvalid, "the list of terminals is not valid")
		}
		if err := s.restored(ctx); err != nil {
			s.dependencies.Logger.Error("compare the terminals of a node", "node", nodeID, "error", err)
			return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the hub does not know its terminals yet")
		}
		return s.compare(nodeID, by, report)
	}
}

func (s *Service) compare(nodeID string, by way, report nodelink.TerminalSync) (nodelink.TerminalSyncResult, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	result := nodelink.TerminalSyncResult{Close: []string{}}
	if s.stopping {
		return result, nodelink.Errorf(nodelink.CodeUnavailable, "the hub is stopping")
	}
	for _, id := range report.Terminals {
		known := s.sessions[id]
		if s.opening[id] != nodeID && (known == nil || !known.isAt(nodeID, by)) {
			result.Close = append(result.Close, id)
		}
	}
	for _, known := range s.sessions {
		if known.isAt(nodeID, by) {
			poke.Send(known.woken)
		}
	}
	return result, nil
}

func (s *Service) NodeChanged(ctx context.Context, nodeID string, used []nodelink.Capability) {
	if slices.Contains(used, toComputers.capability) && slices.Contains(used, toPhones.capability) {
		return
	}
	if err := s.restored(ctx); err != nil {
		s.dependencies.Logger.Error("end the terminals of a node", "node", nodeID, "error", err)
		return
	}
	s.mutex.Lock()
	defer s.mutex.Unlock()
	for _, unused := range s.sessions {
		if unused.terminal.NodeID == nodeID && !slices.Contains(used, unused.terminal.place().way().capability) {
			unused.stop(errNotUsed)
		}
	}
}

func (s *Service) restored(ctx context.Context) error {
	s.restoring.Lock()
	defer s.restoring.Unlock()
	if s.isRestored {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	rows, err := s.queries.ListTerminals(ctx)
	if err != nil {
		return fmt.Errorf("read the open terminals: %w", err)
	}
	for _, row := range rows {
		if !s.dependencies.StillAllows(identity.Caller{Login: row.Owner}) {
			if err := s.queries.ForgetTerminal(ctx, row.ID); err != nil {
				return fmt.Errorf("forget the terminal of a login that is no longer allowed: %w", err)
			}
			continue
		}
		s.restore(row)
	}
	s.isRestored = true
	return nil
}

func (s *Service) restore(row store.Terminal) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	id := row.ID.String()
	if s.stopping || s.sessions[id] != nil {
		return
	}
	now := s.dependencies.Now()
	left := newSession(Terminal{ID: id, NodeID: row.NodeID, DeviceID: row.DeviceID, Directory: row.Directory, CreatedAt: row.CreatedAt.UTC()}, row.Owner, true, now)
	left.key, left.openedBy = row.RequestKey, row.OpenedBy
	left.awaySince = now
	close(left.announced)
	s.sessions[id] = left
	s.held[row.Owner]++
	s.active.Go(func() { s.follow(left, nil) })
}

func (s *Service) keep(ctx context.Context, opened *session) error {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), storeTimeout)
	defer cancel()
	id, err := uuid.Parse(opened.terminal.ID)
	if err != nil {
		return fmt.Errorf("read the id of a terminal: %w", err)
	}
	err = s.queries.KeepTerminal(ctx, store.KeepTerminalParams{
		ID:        id,
		NodeID:    opened.terminal.NodeID,
		DeviceID:  opened.terminal.DeviceID,
		Owner:     opened.owner,
		Directory: opened.terminal.Directory,
		CreatedAt: opened.terminal.CreatedAt,

		RequestKey: opened.key,
		OpenedBy:   opened.openedBy,
	})
	if err != nil {
		return fmt.Errorf("store a terminal: %w", err)
	}
	return nil
}

func (s *Service) closeOnNode(at place, terminalID string) {
	ctx, cancel := context.WithTimeout(context.Background(), closeTimeout)
	defer cancel()
	if id, err := uuid.Parse(terminalID); err == nil {
		if err := s.queries.ForgetTerminal(ctx, id); err != nil {
			s.dependencies.Logger.Error("forget a terminal", "terminal", terminalID, "error", err)
		}
	}
	err := s.dependencies.Nodes.Call(ctx, at.nodeID, at.way().close, nodelink.TerminalClose{TerminalID: terminalID}, nil)
	if err != nil && !errors.Is(err, nodelink.ErrDisconnected) && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		s.dependencies.Logger.Info("a node closes a terminal with its next link", "node", at.nodeID, "terminal", terminalID, "reason", err)
	}
}

func (s *Service) keepUp(opened *session, current *line) (nodelink.TerminalExit, error) {
	for {
		if current != nil {
			exit, err := opened.use(current)
			if err == nil || !opened.isKept || !isInterruption(err) {
				return exit, err
			}
			opened.lose(current)
		}
		next, err := s.reconnect(opened)
		if err != nil {
			return nodelink.TerminalExit{}, err
		}
		current = next
	}
}

func isInterruption(err error) bool {
	return errors.Is(err, nodelink.ErrDisconnected) || errors.Is(err, nodelink.ErrOverflow) || errors.Is(err, context.DeadlineExceeded) ||
		nodelink.HasCode(err, nodelink.CodeUnavailable) || nodelink.HasCode(err, nodelink.CodeInternal)
}

func (s *Service) reconnect(opened *session) (*line, error) {
	for {
		next, err := s.takeUp(opened)
		if ended := context.Cause(opened.running); ended != nil {
			if next != nil {
				next.stream.Close()
			}
			return nil, ended
		}
		if err == nil || !isInterruption(err) {
			return next, err
		}
		if opened.markAway(s.dependencies.Now()) {
			s.tellChange()
		}
		select {
		case <-opened.running.Done():
		case <-opened.woken:
		case <-time.After(s.limits.retry):
		}
	}
}

func (s *Service) takeUp(opened *session) (*line, error) {
	after, watched := opened.position()
	stream, err := s.dependencies.Nodes.Open(opened.running, opened.terminal.NodeID, opened.terminal.place().way().join, nodelink.TerminalJoin{
		TerminalID: opened.terminal.ID,
		After:      after,
		Watched:    watched,
	})
	if err != nil {
		return nil, err
	}
	first, err := firstOutput(opened.running, stream)
	if err != nil {
		stream.Close()
		return nil, err
	}
	next := newLine(stream, watched)
	if first.Kept == nil || !opened.join(next, first) {
		stream.Close()
		return nil, errProtocol
	}
	opened.tellWhetherWatched()
	s.tellChange()
	return next, nil
}

func firstOutput(ctx context.Context, stream *nodelink.Stream) (nodelink.TerminalOutput, error) {
	ctx, cancel := context.WithTimeout(ctx, openTimeout)
	defer cancel()
	var first nodelink.TerminalOutput
	err := stream.Receive(ctx, &first)
	return first, err
}
