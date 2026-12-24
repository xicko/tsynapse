package agent

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	policyAsk      = "ask"
	policyReadOnly = "read_only"
	policyEdit     = "edit"
)

type provider interface {
	name() string
	models(ctx context.Context, program, version string) ([]nodelink.AgentModel, error)
	loginProblem(ctx context.Context, program, version string) (string, error)
	launch(run run) (launch, error)
	converse(run run, write func(message any) error) conversation
}

type conversation interface {
	send(said prompt) error
	interrupt() error
	receive(line []byte)
	leave()
}

type launch struct {
	arguments   []string
	environment []string
	close       func()
}

type run struct {
	sessionID   string
	program     string
	directory   string
	model       string
	policy      string
	resumeToken string
	patience    time.Duration
	goOn        bool
	attachments string
	report      reporter
	live        liveText
	decide      func(ctx context.Context, asked asking) nodelink.AgentDecision
}

type reporter interface {
	message(text string)
	tool(used step, arguments string)
	result(used step, done stepResult)
	problem(text string)
	resumeWith(token string)
	working()
	idle()
	runsBehind(count int)
	holds(until time.Time)
	rests(until time.Time)
	fail(reason string)
}

func providers() []provider {
	return []provider{claude{}, codex{}}
}
