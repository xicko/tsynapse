package core

import (
	"context"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const WakePatience = 3 * time.Minute

type ActionKind string

const (
	ActionWake         ActionKind = "wake"
	ActionRunJob       ActionKind = "run-job"
	ActionMessage      ActionKind = "message"
	ActionRing         ActionKind = "ring"
	ActionPauseAgents  ActionKind = "pause-agents"
	ActionResumeAgents ActionKind = "resume-agents"
	ActionSendPage     ActionKind = "send-page"
	ActionStartAgent   ActionKind = "start-agent"
	ActionStartRules   ActionKind = "start-rules"
)

type Action struct {
	Kind     ActionKind `json:"kind" enum:"wake,run-job,message,ring,pause-agents,resume-agents,send-page,start-agent,start-rules" doc:"pause-agents: every agent on every computer rests and nothing is ended. resume-agents: those that were paused together go on. send-page: a computer shows a message, and a press on it opens the page. start-agent: a new session without a folder gets a task, and it asks before it does something. start-rules: only for a tag, which then does nothing but start the rules that name it"`
	DeviceID string     `json:"deviceId,omitempty" maxLength:"200" doc:"For wake: the computer that is woken. For ring: the phone that rings. For send-page: the computer that shows it. For start-agent: the computer it works on, absent for the one that it is about, or one with room"`
	JobID    string     `json:"jobId,omitempty" format:"uuid" doc:"Only for run-job: the job that runs now"`
	Text     string     `json:"text,omitempty" maxLength:"500" doc:"Only for message: what the devices of the owner show"`
	Task     string     `json:"task,omitempty" maxLength:"2000" doc:"Only for start-agent: what it should do"`
	URL      string     `json:"url,omitempty" maxLength:"2000" doc:"Only for send-page: the address of the page, with http or https"`
}

type SourceKind string

const (
	SourceRule SourceKind = "rule"
	SourceTag  SourceKind = "tag"
)

type ActionSource struct {
	Kind     SourceKind
	Key      string
	Name     wording.Text
	Data     map[string]string
	DeviceID string
	Happened string
}

type ActionTarget struct {
	Name        wording.Text
	StartsAgent bool
}

type Effect struct {
	Moment     Moment
	For        time.Duration
	JobID      string
	Afterwards time.Duration
	IsEcho     bool
}

func EchoesOf(title, body wording.Text, lasting time.Duration) []Effect {
	var echoes []Effect
	for _, spoken := range wording.Languages {
		shown := []string{title.In(spoken), body.In(spoken)}
		if slices.ContainsFunc(echoes, func(one Effect) bool { return slices.Equal(one.Moment.Texts, shown) }) {
			continue
		}
		echoes = append(echoes, Effect{Moment: Moment{Kind: MomentMessage, Texts: shown}, For: lasting, IsEcho: true})
	}
	return echoes
}

type Deed struct {
	Said    wording.Text
	Effects []Effect
}

type Actions interface {
	Target(ctx context.Context, action Action) (ActionTarget, error)
	Preview(ctx context.Context, action Action) (would wording.Text, err error)
	Run(ctx context.Context, source ActionSource, action Action) (Deed, error)
}

type Waker interface {
	Wakeable(ctx context.Context, deviceID string) error
	Wake(ctx context.Context, deviceID string) error
}

type JobStarter interface {
	Startable(ctx context.Context, jobID uuid.UUID) (ActionTarget, error)
	MayStart(ctx context.Context, jobID uuid.UUID) error
	Start(ctx context.Context, jobID uuid.UUID, source ActionSource) (computerID string, err error)
}

type AgentPauser interface {
	PauseAgents(ctx context.Context) error
	ResumeAgents(ctx context.Context) error
}

type AgentTask struct {
	Text     string
	Title    string
	NodeID   string
	OnlyHere bool
}

type AgentStarter interface {
	WhyNoAgent(ctx context.Context, nodeID string) error
	StartAgent(ctx context.Context, task AgentTask) (place wording.Text, err error)
}

type PageSender interface {
	PageAt(address string) (string, error)
	TakesPages(ctx context.Context, deviceID string) error
	SendPage(ctx context.Context, deviceID, page string, from wording.Text) error
}

type Ringer interface {
	Ringable(ctx context.Context, deviceID string) error
	Ring(ctx context.Context, deviceID string, title wording.Text) error
}
