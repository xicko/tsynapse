package agent

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	policyAsk      = "ask"
	policyReadOnly = "read_only"
	policyEdit     = "edit"
	policyAuto     = "auto"
)

var titles = map[string]string{claudeName: claudeTitle, codexName: codexTitle}

type provider interface {
	name() string
	models(ctx context.Context, program, version string) (offered, error)
	commands(ctx context.Context, program, directory string, skillFolders []string) ([]nodelink.AgentCommand, error)
	loginToMCP(ctx context.Context, program, directory string, login *mcpLogin) error
	mcpServers(ctx context.Context, program, directory string, off []string, patience mcpPatience) ([]nodelink.AgentMCPServer, error)
	account(ctx context.Context, program string) (accountFound, error)
	answer(ctx context.Context, wanted aside) (string, error)
	takesSkills() bool
	loginProblem(ctx context.Context, program, version string) (string, error)
	remembers(ctx context.Context, program, conversation string) (bool, error)
	rewindsWith(version string) bool
	reaches(ctx context.Context, wanted rewindWish) (obstacle string, err error)
	rewind(ctx context.Context, wanted rewindWish) (rewound, error)
	launch(run run) (launch, error)
	converse(run run, write func(message any) error) conversation
}

type conversation interface {
	send(said prompt) error
	interrupt() error
	adjust(ctx context.Context, wanted choices) error
	pauseAuto(ctx context.Context, isPaused bool) error
	choices() choices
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
	effort      string
	policy      string
	resumeToken string
	fork        *nodelink.AgentFork
	startsAnew  bool
	patience    time.Duration
	goOn        bool
	asks        bool
	deviceID    string

	queueProgram string
	repository   string
	lacksOption  bool

	withoutAuto string
	suggests    bool
	titles      bool
	planning    *atomic.Bool
	attachments string
	skills      givenSkills
	serversOff  []string
	report      reporter
	live        liveText
	limits      *limitBoard
	decide      func(ctx context.Context, asked asking) nodelink.AgentDecision
	decideStep  func(ctx context.Context, asked asking) (nodelink.AgentDecision, bool)
	requests    *claudeRequests
	loops       *claudeLoops
	crew        *crew.Desk
}

func (r run) isPlanning() bool {
	return r.planning != nil && r.planning.Load()
}

func (r run) consents(ctx context.Context, asked asking) nodelink.AgentDecision {
	if r.isPlanning() {
		return nodelink.AgentDecision{Reason: unplanned}
	}
	return r.decide(ctx, asked)
}

func (r run) mayChange() {
	if r.planning != nil {
		r.planning.Store(false)
	}
}

type reporter interface {
	message(text string)
	answered(place *nodelink.AgentAnswerPlace)
	tool(used step, arguments string)
	result(used step, done stepResult)
	problem(text string)
	resumeWith(token string)
	working()
	idle()
	runsBehind(count int)
	loops(told []nodelink.AgentLoop)
	beginsRound(at time.Time)
	holds(until time.Time)
	rests(until time.Time)
	fail(reason string)
	failOverloaded(reason string)
	overloaded(isNow bool)
	room(used, size int64)
	tells(detail string)
	suggested(text string)
	titled(text string)
	runs(model, effort string)
	acts(policy, because string)
	stoppedBy(agent, reason string)
	tasks(told nodelink.AgentTasks)
	goal(now nodelink.AgentGoal)
	haltsGoal(text string) bool
	helper(id string, told nodelink.AgentHelper, text, reason string)
	helperSays(id, text string)
	madeBy(program string)
	meets(known []string, kind, prefix string)
}

func (r run) choices() choices {
	return choices{model: r.model, effort: r.effort, policy: r.policy}
}

func providers() []provider {
	return []provider{claude{}, codex{}}
}
