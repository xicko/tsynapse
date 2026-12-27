package agents

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

type toldProviders struct {
	nodelink.AgentProviders
	nodeID string
}

func (s *Service) askProviders(ctx context.Context) (told []toldProviders, problems []AgentProviderProblem) {
	problems = []AgentProviderProblem{}
	var mutex sync.Mutex
	var group sync.WaitGroup
	for _, nodeID := range s.nodes.WithCapability(nodelink.CapabilityAgent) {
		group.Go(func() {
			var answer nodelink.AgentProviders
			err := s.call(ctx, listTimeout, nodeID, nodelink.MethodAgentList, struct{}{}, &answer)
			mutex.Lock()
			defer mutex.Unlock()
			if err != nil {
				problems = append(problems, AgentProviderProblem{NodeID: nodeID, Message: explain(err)})
				return
			}
			told = append(told, toldProviders{AgentProviders: answer, nodeID: nodeID})
		})
	}
	group.Wait()
	slices.SortFunc(problems, func(a, b AgentProviderProblem) int { return cmp.Compare(a.NodeID, b.NodeID) })
	return told, problems
}

func (s *Service) listProviders(ctx context.Context, _ *core.Empty) (*core.Output[AgentProviderList], error) {
	told, problems := s.askProviders(ctx)
	list := AgentProviderList{Items: []AgentProvider{}, Problems: problems}
	used := s.usedModels(ctx)
	for _, node := range told {
		for _, provider := range node.Providers {
			list.Items = append(list.Items, AgentProvider{
				NodeID:      node.nodeID,
				Name:        provider.Name,
				Version:     provider.Version,
				Models:      modelsOf(provider.Models, used[provider.Name]),
				Problem:     shorten.Line(provider.Problem, detailLimit),
				Directories: append([]string{}, node.Roots...),
				Missing:     node.Missing,
				Efforts:     namesOf(provider.Efforts),
				Offers:      namesOf(provider.Offers),
				Limits:      limitsOf(provider.Limits),
				Plans:       provider.Plans,
			})
		}
	}
	slices.SortFunc(list.Items, func(a, b AgentProvider) int {
		return cmp.Or(cmp.Compare(a.NodeID, b.NodeID), cmp.Compare(a.Name, b.Name))
	})
	return &core.Output[AgentProviderList]{Body: list}, nil
}
