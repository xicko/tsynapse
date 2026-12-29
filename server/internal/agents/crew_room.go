package agents

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	leastFreeMemory = 4 << 30
	memoryOfWorker  = 2 << 30

	agentsPerProcessor = 2
	agentsUnmeasured   = 12
)

const (
	hasRoom = iota
	notMeasured
	isAlone
	isFull
)

type crewRoom struct {
	load      *nodelink.AgentLoad
	agents    int
	others    int
	newcomers int
	isPaused  bool
	isMute    bool
}

func (s *Service) UseLoads(loads core.AgentLoads) {
	s.loads = loads
}

const (
	mostProcessors = 256
	mostMemory     = 4 << 40
)

func (s *Service) loadOf(ctx context.Context, nodeID string) (known *nodelink.AgentLoad, isMute bool) {
	if s.loads == nil {
		return nil, false
	}
	load, err := s.loads.LoadOf(ctx, nodeID)
	if err != nil {
		return nil, isAway(err)
	}
	load.Processors = min(max(load.Processors, 1), mostProcessors)
	load.Busy = min(max(load.Busy, 0), 100)
	load.Memory = min(max(load.Memory, 0), mostMemory)
	load.MemoryInUse = min(max(load.MemoryInUse, 0), load.Memory)
	return &load, false
}

func (s *Service) countAgents(ctx context.Context, computers []crewComputer, managerID uuid.UUID) error {
	sessions, err := s.queries.ListAgentSessionsAtWork(ctx)
	if err != nil {
		return fmt.Errorf("count the agents of the computers: %w", err)
	}
	for index := range computers {
		computer := &computers[index]
		computer.agents, computer.others, computer.newcomers = 0, 0, 0
		for _, session := range sessions {
			if session.NodeID != computer.nodeID {
				continue
			}
			computer.agents++
			if session.ID != managerID {
				computer.others++
			}
			if !computer.measured(session.ID.String()) {
				computer.newcomers++
			}
		}
	}
	return nil
}

func (r crewRoom) measured(sessionID string) bool {
	return r.load != nil && slices.ContainsFunc(r.load.Sessions, func(session nodelink.AgentSessionLoad) bool { return session.SessionID == sessionID })
}

func (r crewRoom) freeMemory() int64 {
	return max(0, r.load.Memory-r.load.MemoryInUse)
}

func (r crewRoom) memoryLeft() int64 {
	if r.load == nil {
		return 0
	}
	return r.freeMemory() - int64(r.newcomers)*memoryOfWorker
}

func (r crewRoom) isShortOnMemory() bool {
	return r.load != nil && r.memoryLeft() < leastFreeMemory
}

func (r crewRoom) mostAgents() int {
	if r.load == nil {
		return agentsUnmeasured
	}
	most := agentsPerProcessor * r.load.Processors
	if r.load.Limit != nil {
		most = most * r.load.Limit.Percent / 100
	}
	return max(1, most)
}

func (r crewRoom) lacks() string {
	switch {
	case r.isPaused:
		return "the owner paused all agents there"
	case r.others == 0:
		return ""
	case r.isMute:
		return "it does not answer how busy it is, with " + r.agentsSay()
	case r.isShortOnMemory():
		return fmt.Sprintf("it is short on memory, with %s of %s free and %s", gigabytes(r.freeMemory()), gigabytes(r.load.Memory), r.agentsSay())
	case r.others >= r.mostAgents():
		return r.agentsSay() + " there, as many as it can take"
	default:
		return ""
	}
}

func (r crewRoom) standing() int {
	switch {
	case r.lacks() != "":
		return isFull
	case r.isShortOnMemory():
		return isAlone
	case r.load == nil:
		return notMeasured
	default:
		return hasRoom
	}
}

func (r crewRoom) expecting(coming int) crewRoom {
	r.agents += coming
	r.others += coming
	r.newcomers += coming
	return r
}

func (r crewRoom) freeProcessors() float64 {
	free := 100 - r.load.Busy
	if r.load.Limit != nil {
		left := float64(r.load.Limit.Percent)
		for _, session := range r.load.Sessions {
			left -= session.Processor
		}
		free = min(free, left)
	}
	return max(0, free) / 100 * float64(max(1, r.load.Processors))
}

func (r crewRoom) shareOfWorker() float64 {
	return r.freeProcessors() / float64(1+r.agents+len(r.load.Heavy))
}

func byRoom(left, right crewComputer) int {
	if order := cmp.Compare(left.standing(), right.standing()); order != 0 {
		return order
	}
	switch left.standing() {
	case hasRoom:
		return cmp.Or(cmp.Compare(right.shareOfWorker(), left.shareOfWorker()), cmp.Compare(left.agents, right.agents), cmp.Compare(right.memoryLeft(), left.memoryLeft()))
	case notMeasured:
		return cmp.Compare(left.agents, right.agents)
	default:
		return cmp.Or(cmp.Compare(right.memoryLeft(), left.memoryLeft()), cmp.Compare(left.agents, right.agents))
	}
}

func (r crewRoom) agentsSay() string {
	if r.agents == 1 {
		return "1 agent at work"
	}
	return fmt.Sprintf("%d agents at work", r.agents)
}

func (r crewRoom) says() string {
	agents := r.agentsSay()
	parts := []string{agents}
	if r.load == nil {
		parts = append(parts, "it does not say how busy it is")
	} else {
		parts = []string{
			fmt.Sprintf("processor %.0f%% busy", r.load.Busy),
			fmt.Sprintf("%s of %s memory free", gigabytes(r.freeMemory()), gigabytes(r.load.Memory)),
			agents,
			r.heavySays(),
		}
		if limit := r.load.Limit; limit != nil && limit.Percent > 0 && limit.Percent < 100 {
			parts = append(parts, fmt.Sprintf("agents may take %d%% of the processor", limit.Percent))
		}
	}
	if r.isPaused {
		parts = slices.Insert(parts, 0, "all agents are paused there")
	}
	return strings.Join(parts, ", ")
}

func (r crewRoom) heavySays() string {
	running := 0
	for _, work := range r.load.Heavy {
		if work.Runs {
			running++
		}
	}
	if len(r.load.Heavy) == 0 {
		return "no heavy work"
	}
	return fmt.Sprintf("heavy work: %d running and %d waiting", running, len(r.load.Heavy)-running)
}

func gigabytes(size int64) string {
	return strconv.FormatFloat(math.Round(float64(size)/(1<<30)*10)/10, 'f', -1, 64) + " GB"
}
