package core

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	UsualRunsPerHour = 6
	MostRunsPerHour  = 60
)

type RuleTrigger struct {
	Kind     MomentKind `json:"kind" enum:"device-on,device-off,home,away,message,problem,job-done,job-failed,agent-done,tag" doc:"home and away: the phone comes home or leaves. Only the owner of the phone can use them. message: a device sends a notification of an app that is at most 10 minutes old. problem: the hub finds something that needs attention, and did not say so in the last day. job-done and job-failed: a run of the job ends. A health check only tells a change. agent-done: an agent ended its turn and nothing waits for it. One that a job gave its task does not count, its job does. tag: somebody holds a phone on an NFC tag"`
	DeviceID string     `json:"deviceId,omitempty" maxLength:"200" doc:"For device-on, device-off, home and away: the device that it happens to. For agent-done: the computer of the agent, absent for every computer"`
	AppID    string     `json:"appId,omitempty" maxLength:"200" doc:"Only for message: the app that it is from. Absent for every app, and then words are needed"`
	Words    string     `json:"words,omitempty" maxLength:"200" doc:"Only for message: what its title, its text or its conversation contains, from the start of a word. Case, accents and punctuation do not matter"`
	Problem  string     `json:"problem,omitempty" maxLength:"64" doc:"Only for problem: its kind, as in GET /problems. Absent for every kind"`
	JobID    string     `json:"jobId,omitempty" format:"uuid" doc:"Only for job-done and job-failed: the job"`
	TagID    string     `json:"tagId,omitempty" format:"uuid" doc:"Only for tag: the tag"`
}

type SuggestedRule struct {
	Name        string
	Trigger     RuleTrigger
	Actions     []Action
	MostPerHour int32
}

type Named struct {
	ID   string
	Name string
}

type RuleParts struct {
	Jobs     []Named
	Tags     []Named
	Problems []Named
}

type RuleSuggestions interface {
	Parts(ctx context.Context) (RuleParts, error)
	InWords(ctx context.Context, suggested SuggestedRule) (wording.Text, error)
	TurnOn(ctx context.Context, suggested SuggestedRule) (ruleID string, inTheWay []string, err error)
}

type JobNames interface {
	Names(ctx context.Context) ([]Named, error)
}
