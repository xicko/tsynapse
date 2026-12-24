package jobs

import (
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const tag = "jobs"

type JobParameters struct {
	Message string `json:"message,omitempty" maxLength:"500" doc:"For reminder and day_count"`
	Since   string `json:"since,omitempty" format:"date" doc:"For day_count, the day to count from"`
	URL     string `json:"url,omitempty" format:"uri" maxLength:"2000" doc:"For health_check"`
}

type JobRun struct {
	ID            string     `json:"id" format:"uuid"`
	Trigger       string     `json:"trigger" enum:"schedule,manual"`
	Status        string     `json:"status" enum:"running,succeeded,failed"`
	Message       string     `json:"message,omitempty"`
	StartedAt     time.Time  `json:"startedAt"`
	FinishedAt    *time.Time `json:"finishedAt,omitempty"`
	Count         int32      `json:"count,omitempty" doc:"Older runs in a row that ended the same way are one entry, with the times of the first of them. This is how many there were. Absent for a single run"`
	LastStartedAt *time.Time `json:"lastStartedAt,omitempty" doc:"When the last of these runs started. Absent for a single run"`
}

type Job struct {
	ID         string        `json:"id" format:"uuid"`
	Name       string        `json:"name"`
	Kind       string        `json:"kind" enum:"reminder,day_count,health_check"`
	Schedule   string        `json:"schedule"`
	TimeZone   string        `json:"timeZone"`
	Parameters JobParameters `json:"parameters"`
	Enabled    bool          `json:"enabled"`
	NextRunAt  *time.Time    `json:"nextRunAt,omitempty"`
	LastRun    *JobRun       `json:"lastRun,omitempty"`
	Healthy    *bool         `json:"healthy,omitempty" doc:"What a health check found last. Absent before the first check and for other kinds"`
	CreatedAt  time.Time     `json:"createdAt"`
	UpdatedAt  time.Time     `json:"updatedAt"`
}

type PathInput struct {
	JobID string `path:"jobId" format:"uuid"`
}

type CreateJobInput struct {
	Body struct {
		Name       string        `json:"name" minLength:"1" maxLength:"100"`
		Kind       string        `json:"kind" enum:"reminder,day_count,health_check"`
		Schedule   string        `json:"schedule" minLength:"9" maxLength:"100" doc:"A five-field cron expression"`
		TimeZone   string        `json:"timeZone,omitempty" maxLength:"64" default:"UTC" doc:"An IANA time zone"`
		Parameters JobParameters `json:"parameters"`
		Enabled    *bool         `json:"enabled,omitempty" default:"true"`
	}
}

type UpdateJobInput struct {
	PathInput
	Body struct {
		Name       *string        `json:"name,omitempty" minLength:"1" maxLength:"100"`
		Schedule   *string        `json:"schedule,omitempty" minLength:"9" maxLength:"100"`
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
	huma.Register(api, core.Operation("list-job-runs", http.MethodGet, "/jobs/{jobId}/runs", tag, "List the runs of a job, newest first", http.StatusOK), s.listRuns)
	huma.Register(api, core.Operation("run-job", http.MethodPost, "/jobs/{jobId}/runs", tag, "Run a job now", http.StatusAccepted), s.runNow)
}
