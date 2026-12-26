package folders

import (
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	stateTimeout  = 15 * time.Second
	statesLastFor = time.Second
	statesKey     = "states"
)

type judged struct {
	at     time.Time
	states []FolderState
}

func (s *Service) listStates(ctx context.Context, _ *core.Empty) (*core.Output[FolderStateList], error) {
	states, err := s.states(ctx)
	if err != nil {
		return nil, err
	}
	return &core.Output[FolderStateList]{Body: FolderStateList{Items: states}}, nil
}

func (s *Service) states(ctx context.Context) ([]FolderState, error) {
	s.mutex.Lock()
	known := s.judged
	s.mutex.Unlock()
	if since := s.dependencies.Now().Sub(known.at); known.states != nil && since >= 0 && since < statesLastFor {
		return known.states, nil
	}
	answers := s.asking.DoChan(statesKey, func() (any, error) {
		return s.askForStates(context.WithoutCancel(ctx))
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case answer := <-answers:
		states, _ := answer.Val.([]FolderState)
		return states, answer.Err
	}
}

func (s *Service) askForStates(ctx context.Context) ([]FolderState, error) {
	asked := s.dependencies.Now()
	folders, err := s.queries.ListFolders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list the folders: %w", err)
	}
	ids := make([]uuid.UUID, 0, len(folders))
	for _, folder := range folders {
		ids = append(ids, folder.ID)
	}
	computers, err := s.queries.ListFolderComputers(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("list the computers of the folders: %w", err)
	}
	trusted, err := s.whoIsTrusted(ctx)
	if err != nil {
		return nil, err
	}
	able := s.dependencies.Nodes.WithCapability(nodelink.CapabilityFolders)
	holders := map[uuid.UUID][]holder{}
	joined := map[holding]uuid.UUID{}
	for _, computer := range computers {
		_, isTrusted := trusted[computer.NodeID]
		if !isTrusted || !slices.Contains(able, computer.NodeID) || !computer.IsKept || computer.EngineID == nil || textOf(computer.Problem, computer.EngineProblem) != "" {
			continue
		}
		holders[computer.FolderID] = append(holders[computer.FolderID], holder{nodeID: computer.NodeID, engineID: *computer.EngineID})
		joined[holding{computer.FolderID, computer.NodeID}] = computer.Joining
	}
	told := s.askEach(ctx, joined)
	states := []FolderState{}
	for _, folder := range folders {
		beside := holders[folder.ID]
		for index := range beside {
			beside[index].told = told[holding{folder.ID, beside[index].nodeID}]
		}
		states = append(states, judge(folder.ID.String(), beside)...)
	}
	s.mutex.Lock()
	s.judged = judged{at: asked, states: states}
	s.mutex.Unlock()
	return states, nil
}

type holding struct {
	folderID uuid.UUID
	nodeID   string
}

func (s *Service) askEach(ctx context.Context, joined map[holding]uuid.UUID) map[holding]*nodelink.FolderState {
	nodeIDs := map[string]bool{}
	for held := range joined {
		nodeIDs[held.nodeID] = true
	}
	told := map[holding]*nodelink.FolderState{}
	var mutex sync.Mutex
	var group sync.WaitGroup
	for nodeID := range nodeIDs {
		group.Go(func() {
			ctx, cancel := context.WithTimeout(ctx, stateTimeout)
			defer cancel()
			var answer nodelink.FolderStates
			if err := s.dependencies.Nodes.Call(ctx, nodeID, nodelink.MethodFoldersState, struct{}{}, &answer); err != nil {
				s.dependencies.Logger.Debug("a computer does not tell how its folders are", "node", nodeID, "reason", err)
				return
			}
			mutex.Lock()
			defer mutex.Unlock()
			for _, state := range answer.Folders {
				folderID, err := uuid.Parse(state.ID)
				held := holding{folderID, nodeID}
				if joining, isHeld := joined[held]; err == nil && isHeld && state.Joining == joining.String() {
					told[held] = &state
				}
			}
		})
	}
	group.Wait()
	return told
}
