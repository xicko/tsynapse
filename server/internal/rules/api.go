package rules

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const group = "rules"

type RuleTrigger struct {
	Kind     core.MomentKind `json:"kind" enum:"device-on,device-off,home,away,message,problem,job-done,job-failed,agent-done,tag" doc:"home and away: the phone comes home or leaves. Only the owner of the phone can use them. message: a device sends a notification of an app that is at most 10 minutes old. problem: the hub finds something that needs attention, and did not say so in the last day. job-done and job-failed: a run of the job ends. A health check only tells a change. agent-done: an agent ended its turn and nothing waits for it. One that a job gave its task does not count, its job does. tag: somebody holds a phone on an NFC tag"`
	DeviceID string          `json:"deviceId,omitempty" maxLength:"200" doc:"For device-on, device-off, home and away: the device that it happens to. For agent-done: the computer of the agent, absent for every computer"`
	AppID    string          `json:"appId,omitempty" maxLength:"200" doc:"Only for message: the app that it is from. Absent for every app, and then words are needed"`
	Words    string          `json:"words,omitempty" maxLength:"200" doc:"Only for message: what its title, its text or its conversation contains, from the start of a word. Case, accents and punctuation do not matter"`
	Problem  string          `json:"problem,omitempty" maxLength:"64" doc:"Only for problem: its kind, as in GET /problems. Absent for every kind"`
	JobID    string          `json:"jobId,omitempty" format:"uuid" doc:"Only for job-done and job-failed: the job"`
	TagID    string          `json:"tagId,omitempty" format:"uuid" doc:"Only for tag: the tag"`
}

type RuleAction struct {
	core.Action
	TargetName string `json:"targetName,omitempty" doc:"The name of the device or the job, or the text of the message. Absent when it is gone, and then this action fails"`
}

type RuleRun struct {
	ID      string    `json:"id" format:"uuid"`
	State   string    `json:"state" enum:"done,failed,skipped" doc:"skipped: it happened, and the rule did nothing"`
	Message string    `json:"message" doc:"What was done, or why not, in words"`
	At      time.Time `json:"at" doc:"The last time, when there were several"`
	Count   int32     `json:"count,omitempty" doc:"How often in a row it was skipped for this reason. Absent for once"`
}

type Rule struct {
	ID          string       `json:"id" format:"uuid"`
	Name        string       `json:"name"`
	Trigger     RuleTrigger  `json:"trigger"`
	TriggerName string       `json:"triggerName,omitempty" doc:"The name of the device, the app, the job or the tag, or what the problem is, as a sentence. Absent for messages of every app, for every problem and for agents on every computer, and for a device, a job or a tag that is gone, and then the rule never runs"`
	Actions     []RuleAction `json:"actions" nullable:"false" doc:"Done in this order. When one fails, the others still run"`
	MostPerHour int32        `json:"mostPerHour" doc:"More often than this it is skipped"`
	Enabled     bool         `json:"enabled"`
	LastRanAt   *time.Time   `json:"lastRanAt,omitempty" doc:"When it last did something. Absent before the first time"`
	LastRun     *RuleRun     `json:"lastRun,omitempty" doc:"The newest entry of its runs, also one that was skipped"`
	CreatedAt   time.Time    `json:"createdAt"`
}

type RuleTrialStep struct {
	Text    string `json:"text" doc:"What the action would do, in words"`
	Problem string `json:"problem,omitempty" doc:"Why it would fail now"`
}

type RuleTrial struct {
	Works   bool            `json:"works" doc:"True when nothing stands in the way now. Whether the rule is turned on does not count"`
	Problem string          `json:"problem,omitempty" doc:"Why the rule would be skipped now"`
	Steps   []RuleTrialStep `json:"steps" nullable:"false"`
}

type PathInput struct {
	RuleID string `path:"ruleId" format:"uuid"`
}

type CreateRuleInput struct {
	Body struct {
		Name        string        `json:"name" minLength:"1" maxLength:"100"`
		Trigger     RuleTrigger   `json:"trigger"`
		Actions     []core.Action `json:"actions" nullable:"false" minItems:"1" maxItems:"3"`
		MostPerHour int32         `json:"mostPerHour,omitempty" minimum:"1" maximum:"60" default:"6"`
		Enabled     bool          `json:"enabled,omitempty" doc:"A rule does nothing before it is turned on"`
	}
}

type UpdateRuleInput struct {
	PathInput
	Body struct {
		Name        *string       `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Trigger     *RuleTrigger  `json:"trigger,omitempty"`
		Actions     []core.Action `json:"actions,omitempty" nullable:"false" minItems:"1" maxItems:"3"`
		MostPerHour *int32        `json:"mostPerHour,omitempty" minimum:"1" maximum:"60"`
		Enabled     *bool         `json:"enabled,omitempty"`
	}
}

type RunsInput struct {
	PathInput
	core.PageInput
}

func (s *Service) Register(parent huma.API, _ chi.Router) {
	api := huma.NewGroup(parent)
	api.UseMiddleware(onlyForAPerson(parent))
	huma.Register(api, core.Operation("list-rules", http.MethodGet, "/rules", group, "List the caller's rules, newest first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("create-rule", http.MethodPost, "/rules", group, "Create a rule: when something happens, do something", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("get-rule", http.MethodGet, "/rules/{ruleId}", group, "Read a rule", http.StatusOK), s.get)
	huma.Register(api, core.Operation("update-rule", http.MethodPatch, "/rules/{ruleId}", group, "Change a rule, or turn it on or off", http.StatusOK), s.update)
	huma.Register(api, core.Operation("delete-rule", http.MethodDelete, "/rules/{ruleId}", group, "Delete a rule and its runs", http.StatusNoContent), s.remove)
	huma.Register(api, core.Operation("list-rule-runs", http.MethodGet, "/rules/{ruleId}/runs", group, "List when a rule ran or was skipped, newest first", http.StatusOK), s.listRuns)
	huma.Register(api, core.Operation("try-rule", http.MethodPost, "/rules/{ruleId}/trials", group, "Say what a rule would do now, without doing it", http.StatusOK), s.try)
}

func onlyForAPerson(api huma.API) func(ctx huma.Context, next func(huma.Context)) {
	return func(ctx huma.Context, next func(huma.Context)) {
		if loginOf(ctx.Context()) == "" {
			_ = huma.WriteErr(api, ctx, http.StatusForbidden, "a rule belongs to a person, and this device has no login")
			return
		}
		next(ctx)
	}
}

func loginOf(ctx context.Context) string {
	caller, _ := identity.FromContext(ctx)
	return caller.Login
}
