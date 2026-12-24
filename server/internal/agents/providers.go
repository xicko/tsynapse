package agents

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *Service) listProviders(ctx context.Context, _ *core.Empty) (*core.Output[AgentProviderList], error) {
	list := AgentProviderList{Items: []AgentProvider{}, Problems: []AgentProviderProblem{}}
	used := s.usedModels(ctx)
	var mutex sync.Mutex
	var group sync.WaitGroup
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		group.Go(func() {
			var answer nodelink.AgentProviders
			err := s.call(ctx, listTimeout, nodeID, nodelink.MethodAgentList, struct{}{}, &answer)
			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				list.Problems = append(list.Problems, AgentProviderProblem{NodeID: nodeID, Message: explain(err)})
				return
			}
			for _, provider := range answer.Providers {
				list.Items = append(list.Items, AgentProvider{
					NodeID:      nodeID,
					Name:        provider.Name,
					Version:     provider.Version,
					Models:      modelsOf(provider.Models, used[provider.Name]),
					Problem:     oneLine(provider.Problem, detailLimit),
					Directories: append([]string{}, answer.Roots...),
					Missing:     answer.Missing,
					Efforts:     namesOf(provider.Efforts),
					Offers:      namesOf(provider.Offers),
					Limits:      limitsOf(provider.Limits),
					Plans:       provider.Plans,
				})
			}
		})
	}
	group.Wait()
	slices.SortFunc(list.Items, func(a, b AgentProvider) int {
		return cmp.Or(cmp.Compare(a.NodeID, b.NodeID), cmp.Compare(a.Name, b.Name))
	})
	slices.SortFunc(list.Problems, func(a, b AgentProviderProblem) int { return cmp.Compare(a.NodeID, b.NodeID) })
	return &core.Output[AgentProviderList]{Body: list}, nil
}
