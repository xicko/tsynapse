package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/livetext"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const livePace = 60 * time.Millisecond

type liveBoards struct {
	mutex  sync.Mutex
	boards map[string]*sharedBoard
}

type sharedBoard struct {
	board *livetext.Board
	users int
}

func newLiveBoards() *liveBoards {
	return &liveBoards{boards: map[string]*sharedBoard{}}
}

func (l *liveBoards) join(sessionID string) (board *livetext.Board, leave func()) {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	shared := l.boards[sessionID]
	if shared == nil {
		shared = &sharedBoard{board: livetext.NewBoard()}
		l.boards[sessionID] = shared
	}
	shared.users++
	return shared.board, sync.OnceFunc(func() {
		l.mutex.Lock()
		defer l.mutex.Unlock()
		shared.users--
		if shared.users == 0 {
			delete(l.boards, sessionID)
		}
	})
}

func (e *Executor) watch(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
	var request nodelink.AgentWatch
	if err := json.Unmarshal(body, &request); err != nil || uuid.Validate(request.SessionID) != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the session is not valid")
	}
	board, leave := e.live.join(request.SessionID)
	defer leave()
	reader := board.Read(livePace)
	defer reader.Close()
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-reader.News():
		}
		frames, err := reader.Take(ctx)
		if err != nil {
			return nil, err
		}
		for _, frame := range frames {
			if err := stream.Send(ctx, frame); err != nil {
				return nil, err
			}
		}
	}
}

func (s *session) opens(kind, tool string) string {
	s.goesOn()
	s.blocks++
	id := fmt.Sprintf("%d-%d", s.run, s.blocks)
	s.live.Open(livetext.Frame{ID: id, Kind: kind, Tool: shorten.Bytes(tool, nameLimit)})
	return id
}

func (s *session) writes(block, text string) {
	s.live.Append(block, text)
}

func (s *session) drops(block string) {
	s.live.End(block, 0)
}

func (s *session) lands(block string, report func()) {
	s.landing = block
	report()
	s.landed(0)
}

func (s *session) landed(number int64) {
	if s.landing != "" {
		s.live.End(s.landing, number)
		s.landing = ""
	}
}
