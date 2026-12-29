package agent

import (
	"context"
	"sync"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const optionsPatience = 10 * time.Second

type options struct {
	patience time.Duration

	mutex sync.Mutex
	last  map[string]offered
}

func newOptions() *options {
	return &options{patience: optionsPatience, last: map[string]offered{}}
}

func (o *options) keep(program string, told offered) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	o.last[program] = told
}

func (o *options) lastOf(program string) (last offered, isKnown bool) {
	o.mutex.Lock()
	defer o.mutex.Unlock()
	last, isKnown = o.last[program]
	return last, isKnown
}

func (e *Executor) startsWith(ctx context.Context, provider provider, program string, request nodelink.AgentStart) (withoutAuto string, suggests bool) {
	if provider.name() == codexName && e.consent.guardsSteps() {
		return nodelink.AgentGuardsSteps, false
	}
	isAuto := request.ApprovalPolicy == policyAuto
	if provider.name() != claudeName || !isAuto && !request.Suggests {
		return "", false
	}
	known, err := e.optionsOf(ctx, provider, program)
	if err != nil {
		e.logger.Warn("the program did not tell its options, so its agent starts without them", "session", request.SessionID, "error", err)
	}
	switch {
	case !isAuto:
	case err != nil:
		withoutAuto = nodelink.AgentRefusesAuto
	case !known.auto:
		withoutAuto = nodelink.AgentProgramHasNoAuto
	}
	return withoutAuto, request.Suggests && known.suggests
}

func (e *Executor) optionsOf(ctx context.Context, provider provider, program string) (offered, error) {
	told, err := e.optionsNow(ctx, provider, program)
	if err == nil {
		e.options.keep(program, told)
		return told, nil
	}
	if last, isKnown := e.options.lastOf(program); isKnown {
		return last, nil
	}
	return offered{}, err
}

func (e *Executor) optionsNow(ctx context.Context, provider provider, program string) (offered, error) {
	ctx, cancel := within(ctx, e.options.patience)
	defer cancel()
	version, err := e.versions.whenTold(ctx, program)
	if err != nil {
		return offered{}, err
	}
	return e.modelsWhenTold(ctx, provider, program, version)
}
