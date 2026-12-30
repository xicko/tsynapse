package agent

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (e *Executor) list(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	_, _ = e.openFolders()
	found := make([]*nodelink.AgentProvider, len(e.providers))
	var group sync.WaitGroup
	for index, provider := range e.providers {
		group.Go(func() { found[index] = e.describe(ctx, provider) })
	}
	group.Wait()
	answer := nodelink.AgentProviders{Providers: []nodelink.AgentProvider{}, Roots: e.allowed(), Missing: e.absent()}
	for _, provider := range found {
		if provider != nil {
			answer.Providers = append(answer.Providers, *provider)
		}
	}
	return answer, nil
}

func (e *Executor) describe(ctx context.Context, provider provider) *nodelink.AgentProvider {
	program, err := e.locate(ctx, provider.name())
	if errors.Is(err, errNotInstalled) {
		return nil
	}
	if err != nil {
		return &nodelink.AgentProvider{Name: provider.name(), Problem: err.Error()}
	}
	version, err := e.versions.of(ctx, program)
	if errors.Is(err, errStands) {
		return &nodelink.AgentProvider{Name: provider.name(), Problem: whyItStands(ctx, provider.name(), program)}
	}
	if err != nil {
		e.logger.Warn("an agent is left out", "provider", provider.name(), "reason", err)
		return nil
	}
	described := &nodelink.AgentProvider{
		Name: provider.name(), Version: version, Plans: true, Limits: e.limits.of(provider.name()),
	}
	var details sync.WaitGroup
	details.Go(func() { described.Problem = e.loginProblem(ctx, provider, program, version) })
	details.Go(func() {
		known, _ := e.modelsOf(ctx, provider, program, version)
		described.Models, described.Efforts, described.Offers = known.models, known.efforts, known.offers()
	})
	details.Wait()
	return described
}
