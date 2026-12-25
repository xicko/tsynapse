package jobs

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/jobs/cron"
	"github.com/xicko/tsynapse/server/internal/jobs/store"
)

const (
	kindReminder    = "reminder"
	kindDayCount    = "day_count"
	kindHealthCheck = "health_check"
	kindAgentPrompt = "agent_prompt"
)

const secondsPerDay = 24 * 60 * 60

var errUnknownZone = errors.New("expected an IANA time zone, such as Europe/London")

type definition struct {
	name       string
	kind       string
	schedule   string
	timeZone   string
	parameters JobParameters
	enabled    bool
	runAt      *time.Time
	limits     JobLimits
}

func definitionOf(row store.Job) (definition, error) {
	parameters, err := parametersOf(row)
	if err != nil {
		return definition{}, err
	}
	return definition{
		name:       row.Name,
		kind:       row.Kind,
		schedule:   row.Schedule,
		timeZone:   row.TimeZone,
		parameters: parameters,
		enabled:    row.Enabled,
		runAt:      row.RunAt,
		limits:     JobLimits{EndsAt: row.EndsAt, MostRuns: row.MostRuns},
	}, nil
}

func parametersOf(row store.Job) (JobParameters, error) {
	var parameters JobParameters
	if err := json.Unmarshal(row.Parameters, &parameters); err != nil {
		return JobParameters{}, fmt.Errorf("read the parameters of job %s: %w", row.ID, err)
	}
	return parameters, nil
}

func loadZone(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, errUnknownZone
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, errUnknownZone
	}
	return location, nil
}

type problems []error

func (p *problems) add(field, reason string) {
	if reason != "" {
		*p = append(*p, &huma.ErrorDetail{Location: "body." + field, Message: reason})
	}
}

func (p *problems) result() error {
	if len(*p) == 0 {
		return nil
	}
	return huma.NewError(http.StatusUnprocessableEntity, "validation failed", *p...)
}

func (d definition) checked(now time.Time) (definition, error) {
	var found problems
	d.name = strings.TrimSpace(d.name)
	if d.name != "" || d.kind != kindAgentPrompt {
		found.add("name", refuseBlank(d.name))
	}
	d.schedule = strings.Join(strings.Fields(d.schedule), " ")
	if d.runAt == nil {
		if _, err := cron.Parse(d.schedule); err != nil {
			found.add("schedule", err.Error())
		}
	}
	d.checkTimes(&found)
	location, err := loadZone(d.timeZone)
	if err != nil {
		found.add("timeZone", err.Error())
		location = time.UTC
	}
	d.checkParameters(&found, now.In(location))
	return d, found.result()
}

func (d definition) checkParameters(found *problems, now time.Time) {
	const message, since, address = "parameters.message", "parameters.since", "parameters.url"
	given := d.parameters
	if d.kind == kindAgentPrompt {
		d.checkPrompt(found)
		return
	}
	if given.Agent != nil {
		found.add("parameters.agent", "this kind of job does not use it")
	}
	switch d.kind {
	case kindReminder:
		found.add(message, refuseBlank(given.Message))
		found.add(since, refuseUnused(given.Since))
		found.add(address, refuseUnused(given.URL))
	case kindDayCount:
		if given.Message != "" {
			found.add(message, refuseBlank(given.Message))
		}
		found.add(since, refuseDate(given.Since, now))
		found.add(address, refuseUnused(given.URL))
	case kindHealthCheck:
		found.add(message, refuseUnused(given.Message))
		found.add(since, refuseUnused(given.Since))
		found.add(address, refuseURL(given.URL))
	}
}

func refuseBlank(value string) string {
	if strings.TrimSpace(value) == "" || strings.ContainsRune(value, 0) {
		return "expected text that is not blank"
	}
	return ""
}

func refuseUnused(value string) string {
	if value != "" {
		return "this kind of job does not use it"
	}
	return ""
}

func refuseDate(value string, now time.Time) string {
	days, err := daysSince(value, now)
	if err != nil {
		return "expected a date, such as 2026-01-31"
	}
	if days < 0 {
		return "expected a date that is not in the future"
	}
	return ""
}

func refuseURL(value string) string {
	parsed, err := url.Parse(value)
	if err != nil || !isWebScheme(parsed.Scheme) || parsed.Hostname() == "" {
		return "expected an http or https address"
	}
	if parsed.User != nil {
		return "a user name or password in the address is not allowed"
	}
	if port := parsed.Port(); port != "" {
		if number, err := strconv.ParseUint(port, 10, 16); err != nil || number == 0 {
			return "expected a port from 1 to 65535"
		}
	}
	if isRefusedHost(parsed.Hostname()) {
		return "loopback, link-local, multicast, cloud metadata and Tailscale service addresses are not allowed"
	}
	return ""
}

func daysSince(date string, now time.Time) (int, error) {
	since, err := time.Parse(time.DateOnly, date)
	if err != nil {
		return 0, fmt.Errorf("read a date: %w", err)
	}
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	return int((today.Unix() - since.Unix()) / secondsPerDay), nil
}
