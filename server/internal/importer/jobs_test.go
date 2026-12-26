package importer

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
	"github.com/xicko/tsynapse/server/internal/jobs"
)

func job(id, kind, schedule string, data any) bson.M {
	return bson.M{"_id": id, "name": id, "type": kind, "cronExpression": schedule, "data": data, "isActive": true}
}

func TestImportedJobsAreOffAndCanBeSwitchedOn(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	zone, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	w.importer.Options.Zone = zone
	w.insert(tsync.Jobs,
		job("reminder", "REMINDER", "@weekdays", bson.M{"message": "Water"}),
		job("bare reminder", "REMINDER", "0 9 * * *", bson.M{}),
		job("count", "COUNT", "0 9 */2 * 1", bson.M{"startDate": "2026-1-5", "message": " days "}),
		job("count from a date", "COUNT", "0 9 * * *", bson.M{"startDate": time.Date(2026, 1, 4, 20, 0, 0, 0, time.UTC)}),
		job("check", "HEALTHCHECK", "0 */5 * * * *", bson.M{"url": " https://site.example:8443/health "}),
	)
	report := w.run()
	if got := countsOf(report)[kindJobs]; got != (counts{found: 5, imported: 5}) {
		t.Fatalf("counted %+v, %+v", got, report.section(kindJobs).Skipped)
	}
	if remarks := strings.Join(report.Remarks, "\n"); !strings.Contains(remarks, "5 of the jobs in this run are switched on in tsync") || !strings.Contains(remarks, "Asia/Tokyo") {
		t.Errorf("the remarks are %s", remarks)
	}
	api := coretest.Serve(t, jobs.New(w.fixture.Dependencies, nil), coretest.Caller)
	listed := coretest.Decode[struct {
		Items []jobs.Job `json:"items"`
	}](t, api.Get("/jobs").Body.Bytes())
	want := map[string]jobs.JobParameters{
		"reminder":          {Message: "Water"},
		"bare reminder":     {Message: "Take a break"},
		"count":             {Message: "days", Since: "2026-01-05"},
		"count from a date": {Since: "2026-01-05"},
		"check":             {URL: "https://site.example:8443/health"},
	}
	if len(listed.Items) != len(want) {
		t.Fatalf("the hub lists %+v", listed.Items)
	}
	for _, item := range listed.Items {
		if item.Enabled || item.TimeZone != "Asia/Tokyo" || item.Parameters != want[item.Name] {
			t.Errorf("a job became %+v", item)
		}
		response := api.Patch("/jobs/"+item.ID, map[string]any{"enabled": true})
		coretest.WantStatus(t, response.Code, http.StatusOK)
	}
}

func TestJobsThatCannotBeImported(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	future := time.Now().Add(72 * time.Hour).Format("2006/01/02")
	reasons := map[string]string{}
	for _, test := range []struct {
		document bson.M
		reason   string
	}{
		{job("kind", "SHELL", "0 9 * * *", bson.M{}), "no such kind"},
		{job("no kind", "", "0 9 * * *", nil), "no such kind"},
		{job("schedule", "REMINDER", "whenever", bson.M{}), "schedule cannot be read"},
		{job("number", "REMINDER", "5", bson.M{}), "schedule cannot be read"},
		{job("never", "REMINDER", "0 0 30 2 *", bson.M{}), "does not accept its schedule"},
		{job("no start", "COUNT", "0 9 * * *", bson.M{}), "start date"},
		{job("odd start", "COUNT", "0 9 * * *", bson.M{"startDate": "soon"}), "start date"},
		{job("future", "COUNT", "0 9 * * *", bson.M{"startDate": future}), "in the future"},
		{job("own check", "HEALTHCHECK", "0 9 * * *", bson.M{}), "has no address"},
		{job("local", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://localhost:3000"}), "the computer that runs tsync"},
		{job("loopback", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://127.0.0.1"}), "the computer that runs tsync"},
		{job("mapped", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://[::ffff:127.0.0.1]/"}), "the computer that runs tsync"},
		{job("carried", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://[::127.0.0.1]/"}), "the computer that runs tsync"},
		{job("link-local", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://169.254.10.1/"}), "does not check link-local"},
		{job("login", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "https://me:pw@site.example"}), "does not accept the address"},
		{job("scheme", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "ftp://site.example"}), "does not accept the address"},
		{job("port", "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://site.example:0"}), "does not accept the address"},
		{job("data", "HEALTHCHECK", "0 9 * * *", "text"), "has no address"},
	} {
		w.insert(tsync.Jobs, test.document)
		reasons[test.document["_id"].(string)] = test.reason
	}
	for _, world := range []*world{w.dry(), w} {
		report := world.run()
		if got := countsOf(report)[kindJobs]; got != (counts{found: len(reasons), skipped: len(reasons)}) {
			t.Errorf("counted %+v", got)
		}
		for _, reason := range reasons {
			w.wantReason(report, kindJobs, reason)
		}
	}
}

func TestTheHubAcceptsEveryAddressThatIsImported(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	hosts := []string{
		"0.0.0.0", "0.1.2.3", "1.0.0.0", "126.255.255.255", "127.0.0.1", "127.255.255.254", "128.0.0.0",
		"169.253.255.255", "169.254.10.1", "169.254.169.254", "169.255.0.0", "168.63.129.15", "168.63.129.16", "192.0.0.192", "192.0.0.193",
		"223.255.255.255", "224.0.0.1", "239.255.255.255", "240.0.0.1", "255.255.255.255",
		"100.64.0.9", "100.100.100.100", "100.100.100.101", "100.100.100.200", "10.0.0.5", "192.168.0.20", "192.0.2.10",
		"[::]", "[::1]", "[::2]", "[::127.0.0.1]", "[::192.0.2.10]", "[::ffff:127.0.0.1]", "[::ffff:192.0.2.10]", "[::ffff:169.254.169.254]",
		"[::ffff:0:169.254.169.254]", "[::ffff:0:10.0.0.5]", "[fe7f::1]", "[fe80::1]", "[fe80::1%25en0]", "[febf::1]", "[fec0::1]", "[ff02::1]",
		"[fd00:ec2::254]", "[fd00:ec3::254]", "[fd20:ce::254]", "[fd20:ce::253]", "[fd7a:115c:a1e0::53]", "[fd7a:115c:a1e0::54]",
		"[64:ff9b::7f00:1]", "[64:ff9b::808:808]", "[64:ff9b:1::a00:5]", "[64:ff9b:2::a00:5]", "[2002:a9fe:a9fe::]", "[2002:808:808::7f00:1]",
		"[fd7a:115c:a1e0:b1a:0:7:7f00:1]", "[fd7a:115c:a1e0:b1a:0:7:a00:5]", "[2001:db8::1]",
		"localhost", "LOCALHOST", "localhost.", "site.localhost", "localhost.example", "site.example", "metadata.example",
	}
	for _, host := range hosts {
		w.insert(tsync.Jobs, job(host, "HEALTHCHECK", "0 9 * * *", bson.M{"url": "http://" + host + ":8080/health"}))
	}
	w.run()
	api := coretest.Serve(t, jobs.New(w.fixture.Dependencies, nil), coretest.Caller)
	accepted := 0
	for _, host := range hosts {
		imported := w.count("SELECT count(*) FROM jobs WHERE name = $1", host) == 1
		if imported {
			accepted++
		}
		response := api.Post("/jobs", map[string]any{
			"name": "again " + host, "kind": "health_check", "schedule": "0 9 * * *", "parameters": map[string]any{"url": "http://" + host + ":8080/health"},
		})
		if (response.Code == http.StatusCreated) != imported {
			t.Errorf("%s: imported %t, but the hub answers %d", host, imported, response.Code)
		}
	}
	if accepted == 0 || accepted == len(hosts) {
		t.Errorf("%d of %d addresses were imported", accepted, len(hosts))
	}
}

func (w *world) wantReason(report Report, kind, reason string) {
	w.t.Helper()
	for _, finding := range report.section(kind).Skipped {
		if strings.Contains(finding.Text, reason) {
			return
		}
	}
	w.t.Errorf("no %s were skipped because %q", kind, reason)
}

func TestNamesOfJobs(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	long := strings.Repeat("ö", 150)
	for _, name := range []any{"Drink", " Drink ", "Drink\x00", long, long, nil, 7} {
		w.insert(tsync.Jobs, bson.M{"name": name, "type": "REMINDER", "cronExpression": "0 9 * * *", "data": bson.M{"message": "a"}})
		w.insert(tsync.Jobs, bson.M{"name": name, "type": "REMINDER", "cronExpression": "0 10 * * *", "data": bson.M{"message": strings.Repeat("ä", 600)}})
	}
	planned, report := w.dry().run(), w.run()
	want := counts{found: 14, imported: 6, present: 8}
	if got := countsOf(report)[kindJobs]; got != want || countsOf(planned)[kindJobs] != want {
		t.Fatalf("planned %+v, counted %+v, want %+v", countsOf(planned)[kindJobs], got, want)
	}
	for _, name := range []string{"Drink", "Drink (tsync)", strings.Repeat("ö", 99) + "…", strings.Repeat("ö", 91) + "… (tsync)", defaultJobName, defaultJobName + " (tsync)"} {
		if w.count("SELECT count(*) FROM jobs WHERE name = $1", name) != 1 {
			t.Errorf("there is no job named %q", name)
		}
	}
	if w.count("SELECT count(*) FROM jobs WHERE char_length(parameters ->> 'message') = 500") != 3 {
		t.Error("the long messages were not cut to the limit of the API")
	}
}

func TestANameThatIsTakenDuringTheImport(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	current, err := w.importer.prepare(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer current.close()
	w.execute("INSERT INTO jobs (name, kind, schedule) VALUES ('Drink', 'reminder', '0 9 * * *')")
	decision, err := current.takeJob(t.Context(), tsync.Job{ID: "a", Name: "Drink", Kind: oldReminder, Schedule: "0 9 * * *"})
	if err != nil || decision.outcome != outcomeImported {
		t.Fatalf("takeJob() = %+v, %v", decision, err)
	}
	if w.count("SELECT count(*) FROM jobs WHERE name = 'Drink (tsync)'") != 1 || w.count("SELECT count(*) FROM jobs") != 2 {
		t.Error("the job did not get a name of its own")
	}
}

func TestOnlySoManyJobsFit(t *testing.T) {
	t.Parallel()
	w := newWorld(t)
	w.execute("INSERT INTO jobs (name, kind, schedule) SELECT 'job ' || number, 'reminder', '0 9 * * *' FROM generate_series(1, $1::integer) AS number", jobLimit-1)
	w.insert(tsync.Jobs, job("a", "REMINDER", "0 9 * * *", bson.M{}), job("b", "REMINDER", "0 9 * * *", bson.M{}))
	for _, world := range []*world{w.dry(), w} {
		report := world.run()
		if got := countsOf(report)[kindJobs]; got != (counts{found: 2, imported: 1, skipped: 1}) {
			t.Errorf("counted %+v", got)
		}
		w.wantSkipped(report, kindJobs, "b", "at most 100 jobs")
	}
}
