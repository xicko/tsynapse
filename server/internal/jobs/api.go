package jobs

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const tag = "jobs"

type JobParameters struct {
	Message string `json:"message,omitempty" maxLength:"500" doc:"For reminder and day_count"`
	Since   string `json:"since,omitempty" format:"date" doc:"For day_count, the day to count from"`
	URL     string `json:"url,omitempty" format:"uri" maxLength:"2000" doc:"For health_check"`

	Agent   *AgentPrompt `json:"agent,omitempty" doc:"For agent_prompt"`
	Command *JobCommand  `json:"command,omitempty" doc:"For command"`
}

type JobRun struct {
	ID            string     `json:"id" format:"uuid"`
	Trigger       string     `json:"trigger" enum:"schedule,manual,rule,tag"`
	StartedBy     string     `json:"startedBy,omitempty" doc:"The rule or the tag that started it, by the name it had then"`
	Status        string     `json:"status" enum:"running,succeeded,failed,skipped" doc:"skipped: a prompt did not go out, or a command that waited for its computer was taken off, changed, paused or overtaken by its next time"`
	Message       string     `json:"message,omitempty" doc:"The result, or what a run that did not start yet waits for" translate:"some"`
	StartedAt     time.Time  `json:"startedAt"`
	FinishedAt    *time.Time `json:"finishedAt,omitempty"`
	Count         int32      `json:"count,omitempty" doc:"Older runs in a row that ended the same way are one entry, with the times of the first of them. This is how many there were. Absent for a single run"`
	LastStartedAt *time.Time `json:"lastStartedAt,omitempty" doc:"When the last of these runs started. Absent for a single run"`
	ExitCode      *int64     `json:"exitCode,omitempty" doc:"How a command ended. Absent when it did not run to its end"`
	HasOutput     bool       `json:"hasOutput,omitempty" doc:"Whether what the command printed can still be read"`
	SessionID     string     `json:"sessionId,omitempty" format:"uuid" doc:"The session of an agent that got the prompt. Absent for several runs in one entry"`
	WokenAt       *time.Time `json:"wokenAt,omitempty" doc:"When the hub woke the computer for this prompt. Absent for several runs in one entry"`
	WaitUntil     *time.Time `json:"waitUntil,omitempty" doc:"Set while a command waits for its computer. It runs once when the computer is back before this time, and else it failed"`
	Waited        bool       `json:"waited,omitempty" doc:"Whether it waited for its computer. Absent for several runs in one entry"`
	ComputerAway  bool       `json:"computerAway,omitempty" doc:"Whether a command did not run because its computer was away. A press with waitHours runs it when the computer is back"`
	AsksSince     *time.Time `json:"asksSince,omitempty" doc:"When the computer of a command with asksFirst was back. The run waits for a press with confirmed"`

	Delivery *RunDelivery `json:"delivery,omitempty" doc:"Where the push message of this run went. Absent when it sent none, for older runs and for several runs in one entry"`

	starter wording.Text
}

type RunDelivery struct {
	Targets []DeliveryTarget `json:"targets" nullable:"false" doc:"Empty when no device takes push messages"`
}

type DeliveryTarget struct {
	Provider string `json:"provider" doc:"The service that carries it, like fcm, bark or ntfy"`
	DeviceID string `json:"deviceId,omitempty" doc:"Absent for ntfy, which does not say who reads a topic"`
	State    string `json:"state" enum:"waiting,sent,dropped" doc:"sent: the service took it, which does not say that a device that is off has shown it. dropped: it was refused or over, a newer one took its place, or it was read elsewhere first"`
}

type Job struct {
	ID          string        `json:"id" format:"uuid"`
	Name        string        `json:"name"`
	Kind        string        `json:"kind" enum:"reminder,day_count,health_check,agent_prompt,command"`
	Schedule    string        `json:"schedule" doc:"Empty for a prompt that goes out one time, at runAt, and for a command that runs only when somebody presses it"`
	TimeZone    string        `json:"timeZone"`
	RunAt       *time.Time    `json:"runAt,omitempty" doc:"When a prompt goes out that is sent one time"`
	Limits      *JobLimits    `json:"limits,omitempty"`
	Parameters  JobParameters `json:"parameters"`
	Enabled     bool          `json:"enabled"`
	NextRunAt   *time.Time    `json:"nextRunAt,omitempty"`
	LastRun     *JobRun       `json:"lastRun,omitempty"`
	Healthy     *bool         `json:"healthy,omitempty" doc:"What a health check found last. Absent before the first check and for other kinds"`
	RunsMade    int32         `json:"runsMade,omitempty" doc:"How often an agent got the prompt since the schedule was turned on"`
	Over        string        `json:"over,omitempty" enum:"done,ended,runs,failures,gone" doc:"Why no more prompts go out: the only one had its time, the end time or the number of runs is reached, 3 runs in a row failed, or the session was deleted"`
	WaitsForYes bool          `json:"waitsForYes,omitempty" doc:"This command came from a device that may not allow it, so it does not run before a phone or tablet does"`
	CreatedAt   time.Time     `json:"createdAt"`
	UpdatedAt   time.Time     `json:"updatedAt"`
}

type PathInput struct {
	JobID string `path:"jobId" format:"uuid"`
}

type CreateJobInput struct {
	Body struct {
		Name       string        `json:"name,omitempty" maxLength:"100" doc:"Only agent_prompt works without one. It is then named after the session or the folder"`
		Kind       string        `json:"kind" enum:"reminder,day_count,health_check,agent_prompt,command"`
		Schedule   string        `json:"schedule,omitempty" maxLength:"100" doc:"A five-field cron expression. Needed unless runAt is given. A command with an empty one, or without one, runs only when somebody presses it"`
		RunAt      *time.Time    `json:"runAt,omitempty" doc:"Send the prompt one time, instead of a schedule. Only for agent_prompt"`
		Limits     *JobLimits    `json:"limits,omitempty" doc:"Only for agent_prompt with a schedule"`
		TimeZone   string        `json:"timeZone,omitempty" maxLength:"64" default:"UTC" doc:"An IANA time zone"`
		Parameters JobParameters `json:"parameters"`
		Enabled    *bool         `json:"enabled,omitempty" default:"true"`
	}
}

type UpdateJobInput struct {
	PathInput
	Body struct {
		Name       *string        `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Schedule   *string        `json:"schedule,omitempty" maxLength:"100" doc:"Takes the place of runAt. Empty for a command that shall run only when somebody presses it"`
		RunAt      *time.Time     `json:"runAt,omitempty" doc:"Takes the place of the schedule"`
		Limits     *JobLimits     `json:"limits,omitempty" doc:"Takes the place of all limits, so an empty one removes them"`
		TimeZone   *string        `json:"timeZone,omitempty" maxLength:"64"`
		Parameters *JobParameters `json:"parameters,omitempty"`
		Enabled    *bool          `json:"enabled,omitempty"`
	}
}

type RunsInput struct {
	PathInput
	core.PageInput
}

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("list-jobs", http.MethodGet, "/jobs", tag, "List jobs, newest first", http.StatusOK), s.list)
	huma.Register(api, core.Operation("create-job", http.MethodPost, "/jobs", tag, "Create a job", http.StatusCreated), s.create)
	huma.Register(api, core.Operation("get-job", http.MethodGet, "/jobs/{jobId}", tag, "Read a job", http.StatusOK), s.get)
	huma.Register(api, core.Operation("update-job", http.MethodPatch, "/jobs/{jobId}", tag, "Change a job", http.StatusOK), s.update)
	huma.Register(api, core.Operation("delete-job", http.MethodDelete, "/jobs/{jobId}", tag, "Delete a job and its runs", http.StatusNoContent), s.remove)
	huma.Register(api, core.Operation("allow-job", http.MethodPut, "/jobs/{jobId}/yes", tag, "Allow a command that waits for a yes", http.StatusOK), s.allow)
	huma.Register(api, core.Operation("list-job-runs", http.MethodGet, "/jobs/{jobId}/runs", tag, "List the runs of a job, newest first", http.StatusOK), s.listRuns)
	huma.Register(api, core.Operation("run-job", http.MethodPost, "/jobs/{jobId}/runs", tag, "Run a job now. A run that waits for its computer is tried again and stays the only one", http.StatusAccepted), s.runNow)
	huma.Register(api, core.Operation("stop-job-run", http.MethodPost, "/jobs/{jobId}/runs/{runId}/stop", tag, "Stop the command of a run, or take off a run that waits", http.StatusNoContent), s.stopRun)
	huma.Register(api, core.Operation("get-job-output", http.MethodGet, "/jobs/{jobId}/runs/{runId}/output", tag, "Read what the command of a run printed", http.StatusOK), s.readOutput)
}
