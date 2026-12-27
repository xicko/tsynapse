package jobs

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/events"
	"github.com/xicko/tsynapse/server/internal/until"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type published struct {
	kind  events.Type
	jobID string
}

type recorder struct {
	mutex  sync.Mutex
	events []published
}

func (r *recorder) Publish(kind events.Type, data any) {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	job, _ := data.(events.JobData)
	r.events = append(r.events, published{kind: kind, jobID: job.JobID})
}

func (r *recorder) take() []published {
	r.mutex.Lock()
	defer r.mutex.Unlock()
	taken := r.events
	r.events = nil
	return taken
}

type pushes struct {
	mutex    sync.Mutex
	messages []core.Message
	failure  error
	stuck    bool
}

func (p *pushes) Send(ctx context.Context, message core.Message) error {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	if p.stuck {
		<-ctx.Done()
		return ctx.Err()
	}
	if p.failure != nil {
		return p.failure
	}
	p.messages = append(p.messages, message)
	return nil
}

func (*pushes) Withdraw(...string) {}

func (*pushes) WithdrawItems(...string) {}

func (*pushes) WithdrawFrom(string, string) {}

func (*pushes) Nudge(string, core.NudgeAbout) {}

func (*pushes) ShowWork(map[string]string, time.Time) {}

func (p *pushes) failWith(err error) {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.failure = err
}

func (p *pushes) getStuck() {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	p.stuck = true
}

func (p *pushes) kept() []core.Message {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	return slices.Clone(p.messages)
}

func (p *pushes) take() []string {
	p.mutex.Lock()
	defer p.mutex.Unlock()
	taken := make([]string, 0, len(p.messages))
	for _, message := range p.messages {
		taken = append(taken, message.Title.String()+": "+message.Body.String())
	}
	p.messages = nil
	return taken
}

type site struct {
	mutex   sync.Mutex
	answer  health
	delay   time.Duration
	visited []string
	aborted int
	current int
	busiest int
}

func (s *site) probe(ctx context.Context, address string) health {
	s.mutex.Lock()
	s.visited = append(s.visited, address)
	s.current++
	s.busiest = max(s.busiest, s.current)
	answer, delay := s.answer, s.delay
	s.mutex.Unlock()
	defer s.leave()
	select {
	case <-ctx.Done():
		s.mutex.Lock()
		defer s.mutex.Unlock()
		s.aborted++
		return health{message: wording.AsIs(ctx.Err().Error())}
	case <-time.After(delay):
		return answer
	}
}

func (s *site) leave() {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.current--
}

func (s *site) counts() (visits, busiest int) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return len(s.visited), s.busiest
}

func (s *site) set(healthy bool, message string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.answer = health{healthy: healthy, message: wording.AsIs(message)}
}

func (s *site) slowDown(delay time.Duration) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.delay = delay
}

type harness struct {
	t            *testing.T
	dependencies core.Dependencies
	events       *recorder
	push         *pushes
	site         *site
	agents       *agentsStandIn
	computer     *computerStandIn
	links        *linksStandIn
	shell        *shellStandIn
	giver        giverStandIn
	moments      momentsTold
	service      *Service
	api          humatest.TestAPI
	cancel       context.CancelFunc
	finished     chan error
	offset       atomic.Int64
}

func onFakeClock(t *testing.T, start string, test func(hub *harness)) {
	t.Helper()
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		hub := newHarness(t, start)
		hub.start()
		test(hub)
	})
}

func newHarness(t *testing.T, start string) *harness {
	t.Helper()
	fixture := coretest.New(databasetest.New(t))
	hub := &harness{t: t, events: &recorder{}, push: &pushes{}, site: &site{}}
	hub.agents = &agentsStandIn{known: map[uuid.UUID]core.PromptProgress{}, moved: make(chan struct{}, 1)}
	hub.site.set(true, "answered 200 OK")
	hub.jump(time.Until(parseTime(t, start)))
	hub.dependencies = fixture.Dependencies
	hub.dependencies.Now = func() time.Time { return time.Now().Add(time.Duration(hub.offset.Load())) }
	hub.dependencies.Config.AllowedLogins = []string{coretest.Caller.Login}
	hub.dependencies.Events = hub.events
	hub.dependencies.Push = hub.push
	hub.dependencies.Prompts = hub.agents
	hub.computer = &computerStandIn{Devices: fixture.Devices}
	hub.dependencies.Devices = hub.computer
	hub.links = &linksStandIn{Nodes: hub.dependencies.Nodes}
	hub.dependencies.Nodes = hub.links
	hub.shell = &shellStandIn{}
	t.Cleanup(hub.stop)
	hub.keepRunsMinutesApart()
	return hub
}

func (h *harness) keepRunsMinutesApart() {
	h.t.Helper()
	h.execute("CREATE SEQUENCE minutes_of_runs")
	h.execute("ALTER TABLE job_runs ALTER COLUMN id SET DEFAULT uuidv7(make_interval(mins => nextval('minutes_of_runs')::int))")
}

func (h *harness) start() {
	h.t.Helper()
	h.service = New(h.dependencies, h.computer)
	h.service.UseGivers(&h.giver)
	h.service.ask = h.shell.ask
	h.service.TellMoments(h.moments.note)
	h.service.probe = h.site.probe
	h.api = coretest.Serve(h.t, h.service, coretest.Caller)
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.finished = make(chan error, 1)
	go func() { h.finished <- h.service.Run(ctx) }()
	synctest.Wait()
}

func (h *harness) stop() {
	h.t.Helper()
	if h.cancel == nil {
		return
	}
	h.cancel()
	h.cancel = nil
	if err := until.Received(h.t, h.finished); err != nil && !errors.Is(err, context.Canceled) {
		h.t.Errorf("Run() = %v", err)
	}
	if left := h.service.active.count(); left != 0 {
		h.t.Errorf("Run() returned before %d runs ended", left)
	}
}

func (a *activeRuns) count() int {
	a.mutex.Lock()
	defer a.mutex.Unlock()
	return len(a.cancels)
}

func (h *harness) sleep(duration time.Duration) {
	h.t.Helper()
	until.StillAfter(duration)
}

func (h *harness) sleepUntil(moment string) {
	h.t.Helper()
	h.sleep(parseTime(h.t, moment).Sub(h.dependencies.Now()))
}

func (h *harness) jump(shift time.Duration) {
	h.offset.Add(int64(shift))
}

func (h *harness) execute(statement string, arguments ...any) {
	h.t.Helper()
	if _, err := h.dependencies.Database.Exec(h.t.Context(), statement, arguments...); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) migrationParts(name string) (up, down string) {
	h.t.Helper()
	migrations, err := database.Migrations()
	if err != nil {
		h.t.Fatal(err)
	}
	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		h.t.Fatal(err)
	}
	up, down, found := strings.Cut(string(content), "-- +goose Down")
	if !found {
		h.t.Fatalf("%s has no way back", name)
	}
	return up, down
}

func (h *harness) executeAll(statements string) {
	h.t.Helper()
	connection, err := h.dependencies.Database.Acquire(h.t.Context())
	if err != nil {
		h.t.Fatal(err)
	}
	defer connection.Release()
	if _, err := connection.Conn().PgConn().Exec(h.t.Context(), "BEGIN;"+statements+"COMMIT;").ReadAll(); err != nil {
		h.t.Fatal(err)
	}
}

func (h *harness) remove(jobID string) {
	h.t.Helper()
	coretest.WantStatus(h.t, h.api.Delete("/jobs/"+jobID).Code, http.StatusNoContent)
	synctest.Wait()
}

func (h *harness) create(body map[string]any) Job {
	h.t.Helper()
	response := h.api.Post("/jobs", body)
	coretest.WantStatus(h.t, response.Code, http.StatusCreated)
	job := coretest.Decode[Job](h.t, response.Body.Bytes())
	if location := response.Header().Get("Location"); location != "/api/v1/jobs/"+job.ID {
		h.t.Fatalf("Location = %q", location)
	}
	synctest.Wait()
	return job
}

func (h *harness) change(jobID string, body map[string]any) Job {
	h.t.Helper()
	response := h.api.Patch("/jobs/"+jobID, body)
	coretest.WantStatus(h.t, response.Code, http.StatusOK)
	synctest.Wait()
	return coretest.Decode[Job](h.t, response.Body.Bytes())
}

func (h *harness) read(jobID string) Job {
	h.t.Helper()
	response := h.api.Get("/jobs/" + jobID)
	coretest.WantStatus(h.t, response.Code, http.StatusOK)
	return coretest.Decode[Job](h.t, response.Body.Bytes())
}

func (h *harness) runs(jobID string) []JobRun {
	h.t.Helper()
	response := h.api.Get("/jobs/" + jobID + "/runs?limit=100")
	coretest.WantStatus(h.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[JobRun]](h.t, response.Body.Bytes()).Items
}

func (h *harness) runNow(jobID string) JobRun {
	h.t.Helper()
	response := h.api.Post("/jobs/" + jobID + "/runs")
	coretest.WantStatus(h.t, response.Code, http.StatusAccepted)
	return coretest.Decode[JobRun](h.t, response.Body.Bytes())
}

func (h *harness) wantRunRefused(jobID string, status int) {
	h.t.Helper()
	coretest.WantStatus(h.t, h.api.Post("/jobs/"+jobID+"/runs").Code, status)
}

func (h *harness) wantStarts(jobID string, want ...string) {
	h.t.Helper()
	starts := []string{}
	for _, run := range h.runs(jobID) {
		starts = append(starts, run.StartedAt.Format(time.RFC3339))
	}
	slices.Reverse(starts)
	if !slices.Equal(starts, want) {
		h.t.Fatalf("runs started at %v, want %v", starts, want)
	}
}

func (h *harness) wantPushes(want ...string) {
	h.t.Helper()
	if got := h.push.take(); !slices.Equal(got, want) {
		h.t.Fatalf("pushed %q, want %q", got, want)
	}
}

func parseTime(t *testing.T, text string) time.Time {
	t.Helper()
	moment, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t.Fatal(err)
	}
	return moment
}

func reminder(name, schedule string) map[string]any {
	return map[string]any{
		"name": name, "kind": "reminder", "schedule": schedule, "parameters": map[string]any{"message": "Stand up"},
	}
}

func healthCheck(schedule string) map[string]any {
	return map[string]any{
		"name": "Shop", "kind": "health_check", "schedule": schedule,
		"parameters": map[string]any{"url": "https://shop.example/health"},
	}
}

func (h *harness) wantNext(job Job, want string) {
	h.t.Helper()
	if job.NextRunAt == nil || job.NextRunAt.Format(time.RFC3339) != want {
		h.t.Fatalf("nextRunAt = %v, want %s", job.NextRunAt, want)
	}
}
