package throttle

import (
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const (
	firstStrays = 300 * time.Millisecond
	laterStrays = 10 * time.Second
)

type strays struct {
	logger    *slog.Logger
	isLimited func(group string) bool

	mutex     sync.Mutex
	trees     map[*sliceSeat]*processes.Tree
	joined    chan struct{}
	isLooking bool
}

func newStrays(logger *slog.Logger, isLimited func(group string) bool) *strays {
	return &strays{logger: logger, isLimited: isLimited, trees: map[*sliceSeat]*processes.Tree{}, joined: make(chan struct{}, 1)}
}

func (s *strays) follow(seat *sliceSeat, tree *processes.Tree) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if seat.hasLeft {
		return
	}
	s.trees[seat] = tree
	if !s.isLooking {
		s.isLooking = true
		go s.keepLooking()
		return
	}
	select {
	case s.joined <- struct{}{}:
	default:
	}
}

func (s *strays) forget(seat *sliceSeat) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	seat.hasLeft = true
	delete(s.trees, seat)
}

func (s *strays) keepLooking() {
	wait := firstStrays
	for {
		select {
		case <-s.joined:
			wait = firstStrays
		case <-time.After(wait):
			if !s.look() {
				return
			}
			wait = min(3*wait, laterStrays)
		}
	}
}

func (s *strays) look() (goesOn bool) {
	s.mutex.Lock()
	trees := maps.Clone(s.trees)
	s.isLooking = len(trees) > 0
	s.mutex.Unlock()
	if len(trees) > 0 {
		s.gather(trees)
	}
	return len(trees) > 0
}

func (s *strays) gather(trees map[*sliceSeat]*processes.Tree) {
	seen, err := processes.Look()
	if err != nil {
		return
	}
	own := groupOf("self")
	for seat, tree := range trees {
		for _, member := range tree.Members(seen) {
			id := strconv.Itoa(member.ID)
			group := groupOf(id)
			if group == "" || strings.Contains(group, filepath.Base(seat.folder)) || group != own && s.isLimited(group) {
				continue
			}
			if err := write(seat.folder, membersFile, id); err != nil {
				s.logger.Debug("a process of an agent stays outside of the limit", "error", err)
			}
		}
	}
}

func groupOf(process string) string {
	group, err := fs.ReadFile(os.DirFS("/proc"), process+"/cgroup")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(group))
}
