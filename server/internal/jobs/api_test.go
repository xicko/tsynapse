package jobs

import (
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

const missingID = "0197f3a0-0000-7000-8000-000000000000"

func TestJobsAreStored(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(map[string]any{
			"name": "  Shop ", "kind": "health_check", "schedule": " */5  9-17 * *  MON-FRI ", "timeZone": "Asia/Tokyo",
			"parameters": map[string]any{"url": "https://shop.example/health?a=1&b=2"}, "enabled": false,
		})
		if job.Name != "Shop" || job.Schedule != "*/5 9-17 * * MON-FRI" || job.TimeZone != "Asia/Tokyo" || job.Kind != "health_check" ||
			job.Parameters != (JobParameters{URL: "https://shop.example/health?a=1&b=2"}) || job.Enabled ||
			job.NextRunAt != nil || job.LastRun != nil || !job.CreatedAt.Equal(parseTime(t, "2026-01-05T12:00:10Z")) {
			t.Fatalf("unexpected job %+v", job)
		}
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		if got := hub.read(job.ID); got.ID != job.ID || got.Parameters != job.Parameters {
			t.Fatalf("unexpected job %+v", got)
		}

		hub.sleepUntil("2026-01-05T12:03:10Z")
		changed := hub.change(job.ID, map[string]any{"name": "Store"})
		if changed.Name != "Store" || changed.Schedule != job.Schedule || changed.Parameters != job.Parameters || changed.Enabled ||
			!changed.UpdatedAt.Equal(parseTime(t, "2026-01-05T12:03:10Z")) || !changed.CreatedAt.Equal(job.CreatedAt) {
			t.Fatalf("unexpected job %+v", changed)
		}
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}

		hub.remove(job.ID)
		if got := hub.events.take(); !slices.Equal(got, []published{{events.JobUpdated, job.ID}}) {
			t.Fatalf("published %v", got)
		}
		coretest.WantStatus(t, hub.api.Get("/jobs/"+job.ID).Code, http.StatusNotFound)
	})
}

func TestAJobIsEnabledInUTCUnlessToldOtherwise(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		job := hub.create(reminder("Break", "0 9 * * *"))
		if !job.Enabled || job.TimeZone != "UTC" {
			t.Fatalf("unexpected job %+v", job)
		}
	})
}

func TestJobsAreListedNewestFirst(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		first := hub.create(reminder("First", "0 9 * * *"))
		second := hub.create(reminder("Second", "0 9 * * *"))
		third := hub.create(reminder("Third", "0 9 * * *"))
		hub.runNow(first.ID)
		hub.sleep(1)
		latest := hub.runNow(first.ID)
		hub.sleep(1)

		page := hub.list("?limit=2")
		if len(page.Items) != 2 || page.Items[0].ID != third.ID || page.Items[1].ID != second.ID || page.Items[0].LastRun != nil {
			t.Fatalf("unexpected first page %+v", page)
		}
		page = hub.list("?limit=2&cursor=" + page.NextCursor)
		if len(page.Items) != 1 || page.Items[0].ID != first.ID || page.NextCursor != "" {
			t.Fatalf("unexpected last page %+v", page)
		}
		if last := page.Items[0].LastRun; last == nil || last.ID != latest.ID || last.Status != "succeeded" {
			t.Fatalf("lastRun = %+v", last)
		}
		coretest.WantStatus(t, hub.api.Get("/jobs?cursor=x").Code, http.StatusBadRequest)
		coretest.WantStatus(t, hub.api.Get("/jobs/"+first.ID+"/runs?cursor=x").Code, http.StatusBadRequest)
	})
}

func (h *harness) list(query string) core.Page[Job] {
	h.t.Helper()
	response := h.api.Get("/jobs" + query)
	coretest.WantStatus(h.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[Job]](h.t, response.Body.Bytes())
}

func TestNamesAreUnique(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		hub.create(reminder("Break", "0 9 * * *"))
		other := hub.create(reminder("Lunch", "0 9 * * *"))
		created := hub.api.Post("/jobs", reminder(" Break", "0 9 * * *"))
		wantNamed(t, "a taken name, on create", http.StatusConflict, created.Code, created.Body.Bytes(), "body.name")
		changed := hub.api.Patch("/jobs/"+other.ID, map[string]any{"name": "Break"})
		wantNamed(t, "a taken name, on change", http.StatusConflict, changed.Code, changed.Body.Bytes(), "body.name")
		if job := hub.change(other.ID, map[string]any{"name": "Lunch"}); job.Name != "Lunch" {
			t.Fatalf("unexpected job %+v", job)
		}
	})
}

func TestMissingJobs(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		path := "/jobs/" + missingID
		for name, status := range map[string]int{
			"get":    hub.api.Get(path).Code,
			"change": hub.api.Patch(path, map[string]any{"enabled": false}).Code,
			"delete": hub.api.Delete(path).Code,
			"runs":   hub.api.Get(path + "/runs").Code,
			"run":    hub.api.Post(path + "/runs").Code,
		} {
			if status != http.StatusNotFound {
				t.Errorf("%s: status = %d", name, status)
			}
		}
		coretest.WantStatus(t, hub.api.Get("/jobs/1").Code, http.StatusUnprocessableEntity)
		if got := hub.events.take(); len(got) != 0 {
			t.Fatalf("published %v", got)
		}
	})
}

func TestBadInputNamesTheField(t *testing.T) {
	jobs := map[string]map[string]any{
		"reminder":     reminder("Break", "0 9 * * *"),
		"health_check": healthCheck("0 9 * * *"),
		"day_count": {
			"name": "Move", "kind": "day_count", "schedule": "0 9 * * *", "parameters": map[string]any{"since": "2026-01-01"},
		},
	}
	parameters := func(name, value string) map[string]any {
		return map[string]any{"parameters": map[string]any{name: value}}
	}
	cases := map[string]struct {
		kind   string
		change map[string]any
		field  string
	}{
		"a blank name":                  {"reminder", map[string]any{"name": "   "}, "body.name"},
		"a name with a zero byte":       {"reminder", map[string]any{"name": "a\x00b"}, "body.name"},
		"a long name":                   {"reminder", map[string]any{"name": strings.Repeat("é", 101)}, "body.name"},
		"a reminder without a time":     {"reminder", map[string]any{"schedule": ""}, "body.schedule"},
		"six fields":                    {"reminder", map[string]any{"schedule": "*/10 * * * * *"}, "body.schedule"},
		"an impossible hour":            {"reminder", map[string]any{"schedule": "0 25 * * *"}, "body.schedule"},
		"a date that never comes":       {"reminder", map[string]any{"schedule": "0 0 31 2 *"}, "body.schedule"},
		"an unknown zone":               {"reminder", map[string]any{"timeZone": "Mars/Olympus"}, "body.timeZone"},
		"the zone of the computer":      {"reminder", map[string]any{"timeZone": "Local"}, "body.timeZone"},
		"a path as a zone":              {"reminder", map[string]any{"timeZone": "../../etc/passwd"}, "body.timeZone"},
		"a reminder without words":      {"reminder", map[string]any{"parameters": map[string]any{}}, "body.parameters.message"},
		"a reminder with blank words":   {"reminder", parameters("message", " "), "body.parameters.message"},
		"a message with a zero byte":    {"reminder", parameters("message", "a\x00"), "body.parameters.message"},
		"a reminder with an address":    {"reminder", parameters("url", "https://shop.example"), "body.parameters.url"},
		"a count without a date":        {"day_count", parameters("message", "days"), "body.parameters.since"},
		"a count from no date":          {"day_count", parameters("since", "2026-02-30"), "body.parameters.since"},
		"a count from tomorrow":         {"day_count", parameters("since", "2026-01-06"), "body.parameters.since"},
		"a check without an address":    {"health_check", map[string]any{"parameters": map[string]any{}}, "body.parameters.url"},
		"a check with a message":        {"health_check", parameters("message", "hello"), "body.parameters.message"},
		"a check of a file":             {"health_check", parameters("url", "file:///etc/passwd"), "body.parameters.url"},
		"a check without a host":        {"health_check", parameters("url", "http:///path"), "body.parameters.url"},
		"a check with a password":       {"health_check", parameters("url", "https://me:secret@shop.example"), "body.parameters.url"},
		"a check of a wrong port":       {"health_check", parameters("url", "https://shop.example:99999"), "body.parameters.url"},
		"a check of localhost":          {"health_check", parameters("url", "http://LOCALHOST.:3000"), "body.parameters.url"},
		"a check of loopback":           {"health_check", parameters("url", "http://[::1]:3000"), "body.parameters.url"},
		"a check of the metadata":       {"health_check", parameters("url", "http://169.254.169.254/"), "body.parameters.url"},
		"a check of text":               {"health_check", parameters("url", "shop"), "body.parameters.url"},
		"a parameter that is not known": {"reminder", parameters("sound", "loud"), "body.parameters.sound"},
	}
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		stored := map[string]Job{}
		for kind, body := range jobs {
			body = maps.Clone(body)
			body["name"] = "Stored " + kind
			stored[kind] = hub.create(body)
		}
		for name, testCase := range cases {
			body := maps.Clone(jobs[testCase.kind])
			maps.Copy(body, testCase.change)
			created := hub.api.Post("/jobs", body)
			wantProblem(t, name+", on create", created.Code, created.Body.Bytes(), testCase.field)

			path := "/jobs/" + stored[testCase.kind].ID
			changed := hub.api.Patch(path, testCase.change)
			wantProblem(t, name+", on change", changed.Code, changed.Body.Bytes(), testCase.field)
		}
		if page := hub.list("?limit=100"); len(page.Items) != len(stored) {
			t.Fatalf("%d jobs were stored", len(page.Items))
		}
		for kind, before := range stored {
			if after := hub.read(before.ID); after.Name != before.Name || !after.UpdatedAt.Equal(before.UpdatedAt) || after.Parameters != before.Parameters {
				t.Errorf("the %s changed to %+v", kind, after)
			}
		}
		response := hub.api.Post("/jobs", map[string]any{
			"name": "Everything", "kind": "weekly", "schedule": "0 9 * * *", "parameters": map[string]any{},
		})
		wantProblem(t, "an unknown kind", response.Code, response.Body.Bytes(), "body.kind")
	})
}

func TestEveryWrongFieldIsNamedAtOnce(t *testing.T) {
	onFakeClock(t, "2026-01-05T12:00:10Z", func(hub *harness) {
		response := hub.api.Post("/jobs", map[string]any{
			"name": " ", "kind": "reminder", "schedule": "0 25 * * *", "timeZone": "Mars/Olympus", "parameters": map[string]any{},
		})
		for _, field := range []string{"body.name", "body.schedule", "body.timeZone", "body.parameters.message"} {
			wantProblem(t, "a form full of mistakes", response.Code, response.Body.Bytes(), field)
		}
	})
}

func wantProblem(t *testing.T, name string, status int, body []byte, field string) {
	t.Helper()
	wantNamed(t, name, http.StatusUnprocessableEntity, status, body, field)
}

func wantNamed(t *testing.T, name string, wanted, status int, body []byte, field string) {
	t.Helper()
	if status != wanted {
		t.Errorf("%s: status = %d", name, status)
		return
	}
	problem := coretest.Decode[huma.ErrorModel](t, body)
	named := slices.ContainsFunc(problem.Errors, func(detail *huma.ErrorDetail) bool {
		return detail.Location == field && detail.Message != ""
	})
	if !named {
		t.Errorf("%s: %s is not named in %s", name, field, body)
	}
}
