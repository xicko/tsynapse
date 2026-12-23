package importer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	oldReminder    = "REMINDER"
	oldDayCount    = "COUNT"
	oldHealthCheck = "HEALTHCHECK"

	jobLimit       = 100
	longestJobName = 100
	longestMessage = 500
	longestURL     = 2000
	defaultMessage = "Take a break"
	defaultJobName = "Job of tsync"
)

type jobShape struct {
	kind       string
	schedule   string
	parameters jobParameters
}

type jobParameters struct {
	Message string `json:"message,omitempty"`
	Since   string `json:"since,omitempty"`
	URL     string `json:"url,omitempty"`
}

func (r *run) loadJobs(ctx context.Context, queries *store.Queries) error {
	rows, err := queries.ListJobs(ctx)
	if err != nil {
		return err
	}
	r.jobs = map[string]jobShape{}
	for _, row := range rows {
		shape := jobShape{kind: row.Kind, schedule: row.Schedule}
		if err := json.Unmarshal(row.Parameters, &shape.parameters); err != nil {
			return fmt.Errorf("read the parameters of a job: %w", err)
		}
		r.jobs[row.Name] = shape
	}
	return nil
}

func (r *run) takeJob(ctx context.Context, item tsync.Job) (verdict, error) {
	kind, parameters, problem := r.parametersOf(item)
	if problem != "" {
		return skipped(problem), nil
	}
	converted, problem := r.scheduleOf(item)
	if problem != "" {
		return skipped(problem), nil
	}
	name, shape := cut(clean(item.Name), longestJobName), jobShape{kind: kind, schedule: converted.text, parameters: parameters}
	if name == "" {
		name = defaultJobName
	}
	wantedName, isKnown := r.nameFor(name, shape)
	if isKnown {
		return r.recordPresent(ctx, kindJobs, item.ID)
	}
	if len(r.jobs) >= jobLimit {
		return skipped(fmt.Sprintf("tsynapse holds at most %d jobs", jobLimit)), nil
	}
	decision := verdict{outcome: outcomeImported}
	if converted.hasSeconds {
		decision.notes = append(decision.notes, "its schedule had seconds. In tsynapse it runs at the start of the minute")
	}
	if utf8.RuneCountInString(clean(item.Message)) > longestMessage {
		decision.notes = append(decision.notes, "its message was longer than 500 characters and was cut")
	}
	encoded, err := json.Marshal(parameters)
	if err != nil {
		return verdict{}, fmt.Errorf("encode the parameters: %w", err)
	}
	wanted := store.ImportJobParams{
		Kind: kindJobs, SourceID: item.ID, JobKind: kind, Schedule: converted.text, TimeZone: r.Options.Zone.String(),
		Parameters: encoded, CreatedAt: notAfter(item.CreatedAt, r.Now()),
	}
	wanted.ID = idAt(wanted.CreatedAt)
	for {
		wanted.Name = wantedName
		r.jobs[wantedName] = shape
		added, err := r.addJob(ctx, wanted)
		if err != nil {
			return verdict{}, err
		}
		if added {
			break
		}
		r.jobs[wantedName] = jobShape{}
		wantedName, _ = r.nameFor(name, shape)
	}
	if wanted.Name != name {
		decision.notes = append(decision.notes, "another job has the same name, so (tsync) was added to the name")
	}
	if item.Active {
		r.activeJobs++
	}
	return decision, nil
}

func (r *run) scheduleOf(item tsync.Job) (converted schedule, problem string) {
	converted, err := convertSchedule(item.Schedule)
	if err != nil {
		return schedule{}, err.Error()
	}
	if err := r.Options.CheckSchedule(converted.text); err != nil {
		return schedule{}, "tsynapse does not accept its schedule: " + err.Error()
	}
	return converted, ""
}

func (r *run) addJob(ctx context.Context, wanted store.ImportJobParams) (bool, error) {
	if r.queries == nil {
		return true, nil
	}
	added, err := r.queries.ImportJob(ctx, wanted)
	return added == 1, err
}

func (r *run) recordPresent(ctx context.Context, kind, id string) (verdict, error) {
	if r.queries != nil {
		if err := r.queries.RecordPresent(ctx, store.RecordPresentParams{Kind: kind, SourceID: id}); err != nil {
			return verdict{}, err
		}
	}
	return verdict{outcome: outcomePresent}, nil
}

func (r *run) nameFor(name string, shape jobShape) (candidate string, isKnown bool) {
	candidate = name
	for number := 1; ; number++ {
		present, taken := r.jobs[candidate]
		if !taken || present == shape {
			return candidate, taken
		}
		suffix := " (tsync)"
		if number > 1 {
			suffix = " (tsync " + strconv.Itoa(number) + ")"
		}
		candidate = cut(name, longestJobName-len(suffix)) + suffix
	}
}

func (r *run) parametersOf(item tsync.Job) (kind string, parameters jobParameters, problem string) {
	message := cut(clean(item.Message), longestMessage)
	switch item.Kind {
	case oldReminder:
		if message == "" {
			message = defaultMessage
		}
		return "reminder", jobParameters{Message: message}, ""
	case oldDayCount:
		if item.Since == "" {
			return "", jobParameters{}, "its start date is missing or cannot be read"
		}
		if item.Since > r.Now().In(r.Options.Zone).Format(time.DateOnly) {
			return "", jobParameters{}, "its start date is in the future"
		}
		return "day_count", jobParameters{Message: message, Since: item.Since}, ""
	case oldHealthCheck:
		address, problem := addressOf(item.URL)
		return "health_check", jobParameters{URL: address}, problem
	default:
		return "", jobParameters{}, "tsync has no such kind of job"
	}
}

func addressOf(text string) (address, problem string) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", "it checks the wake nodes of tsync and has no address. tsynapse watches its nodes by itself"
	}
	parsed, err := url.Parse(text)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.Hostname() == "" ||
		parsed.User != nil || len(text) > longestURL || !utf8.ValidString(text) || !isPort(parsed.Port()) {
		return "", "tsynapse does not accept the address that it checks"
	}
	host := strings.TrimSuffix(strings.ToLower(parsed.Hostname()), ".")
	number, err := netip.ParseAddr(host)
	isLocal := err == nil && (number.Unmap().IsLoopback() || number.Unmap().IsUnspecified())
	if isLocal || host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return "", "it checks an address of the computer that runs tsync. Add it by hand with the tailnet address of that computer"
	}
	return text, ""
}

func isPort(text string) bool {
	if text == "" {
		return true
	}
	number, err := strconv.ParseUint(text, 10, 16)
	return err == nil && number > 0
}
