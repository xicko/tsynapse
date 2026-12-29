package load

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"math"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/load/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	askTimeout = 6 * time.Second

	heavyRuns  = "running"
	heavyWaits = "waiting"
)

type Service struct {
	queries  *store.Queries
	nodes    core.Nodes
	projects core.AgentProjects
	events   events.Publisher
	logger   *slog.Logger
	now      func() time.Time
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		queries:  store.New(dependencies.Database),
		nodes:    dependencies.Nodes,
		projects: dependencies.Projects,
		events:   dependencies.Events,
		logger:   dependencies.Logger,
		now:      dependencies.Now,
	}
}

func (s *Service) Run(context.Context) error {
	return nil
}

func (s *Service) read(ctx context.Context, input *loadInput) (*core.Output[AgentLoadList], error) {
	var mutex sync.Mutex
	var group sync.WaitGroup
	list := AgentLoadList{Items: []ComputerLoad{}, Problems: []ComputerLoadProblem{}}
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		if input.NodeID != "" && input.NodeID != nodeID {
			continue
		}
		group.Go(func() {
			told, err := s.LoadOf(ctx, nodeID)
			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				list.Problems = append(list.Problems, problemOf(nodeID, err))
				return
			}
			list.Items = append(list.Items, s.describe(nodeID, told))
		})
	}
	group.Wait()
	if err := s.nameProjects(ctx, list.Items); err != nil {
		return nil, err
	}
	slices.SortFunc(list.Items, func(a, b ComputerLoad) int { return strings.Compare(a.NodeID, b.NodeID) })
	slices.SortFunc(list.Problems, func(a, b ComputerLoadProblem) int { return strings.Compare(a.NodeID, b.NodeID) })
	return &core.Output[AgentLoadList]{Body: list}, nil
}

func (s *Service) nameProjects(ctx context.Context, computers []ComputerLoad) error {
	measured := map[uuid.UUID][]*SessionLoad{}
	for _, computer := range computers {
		for place := range computer.Sessions {
			session := &computer.Sessions[place]
			if id, err := uuid.Parse(session.SessionID); err == nil {
				measured[id] = append(measured[id], session)
			}
		}
	}
	if len(measured) == 0 {
		return nil
	}
	projectIDs, err := s.projects.ProjectsOf(ctx, slices.Collect(maps.Keys(measured)))
	if err != nil {
		return fmt.Errorf("find the projects of the measured sessions: %w", err)
	}
	for id, projectID := range projectIDs {
		for _, session := range measured[id] {
			session.ProjectID = projectID.String()
		}
	}
	return nil
}

func (s *Service) LoadOf(ctx context.Context, nodeID string) (told nodelink.AgentLoad, err error) {
	ctx, cancel := context.WithTimeout(ctx, askTimeout)
	defer cancel()
	err = s.nodes.Call(ctx, nodeID, nodelink.MethodAgentLoad, struct{}{}, &told)
	return told, err
}

func (s *Service) describe(nodeID string, told nodelink.AgentLoad) ComputerLoad {
	computer := ComputerLoad{
		NodeID:     nodeID,
		MeasuredAt: s.now().UTC(),
		Seconds:    float64(told.OverMillis) / 1000,
		Processor:  ProcessorLoad{Count: told.Processors},
		Memory:     MemoryLoad{Total: told.Memory},
		Sessions:   make([]SessionLoad, 0, len(told.Sessions)),
	}
	for _, session := range told.Sessions {
		computer.Processor.Agents += session.Processor
		computer.Memory.Agents += session.Memory
		computer.Sessions = append(computer.Sessions, SessionLoad{
			SessionID: session.SessionID, Processor: session.Processor, Memory: session.Memory, Processes: session.Processes,
		})
	}
	if told.Limit != nil {
		held := HeldLimit(*told.Limit)
		computer.Limit = &held
	}
	for _, work := range told.Heavy {
		state := heavyWaits
		if work.Runs {
			state = heavyRuns
		}
		since := s.now().UTC().Add(-time.Duration(work.ForMillis) * time.Millisecond)
		computer.Heavy = append(computer.Heavy, HeavyWork{SessionID: work.SessionID, Command: work.Command, State: state, Since: since})
	}
	computer.Processor.Agents = tenths(min(100, computer.Processor.Agents))
	computer.Processor.Others = tenths(min(100-computer.Processor.Agents, max(0, told.Busy-computer.Processor.Agents)))
	computer.Memory.Others = max(0, told.MemoryInUse-computer.Memory.Agents)
	return computer
}

func tenths(share float64) float64 {
	return math.Round(share*10) / 10
}

func problemOf(nodeID string, err error) ComputerLoadProblem {
	problem := ComputerLoadProblem{NodeID: nodeID}
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		problem.Message, problem.Outdated = "tsynapse on this computer is too old to measure", true
	case errors.Is(err, nodelink.ErrDisconnected):
		problem.Message = "the computer is not connected"
	case errors.Is(err, context.DeadlineExceeded):
		problem.Message = "the computer did not answer in time"
	default:
		problem.Message = "the computer could not measure"
	}
	return problem
}
