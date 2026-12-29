//go:build darwin || linux

package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node/agent/agenttest"
	"github.com/xicko/tsynapse/server/internal/node/leftovers"
	"github.com/xicko/tsynapse/server/internal/node/skills"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestMain(m *testing.M) {
	slowness = 10
	os.Exit(agenttest.Run(m))
}

type standInHub struct {
	mutex     sync.Mutex
	events    map[string][]nodelink.AgentEvent
	asked     []nodelink.AgentApproval
	reports   []nodelink.AgentSync
	unwanted  []nodelink.AgentRun
	unneeded  []string
	deleted   []string
	contents  contentServer
	accounts  chan nodelink.AgentAccounts
	limit     *nodelink.AgentLimitChoice
	noLimit   int
	answer    func(asked nodelink.AgentApproval) (nodelink.AgentDecision, error)
	crew      func(ctx context.Context, asked nodelink.AgentCrewAsk) (nodelink.AgentCrewAnswer, error)
	failing   error
	forgetful bool
	untrusted bool
}

func newStandInHub() *standInHub {
	return &standInHub{events: map[string][]nodelink.AgentEvent{}}
}

func (h *standInHub) refuses() bool {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return h.untrusted
}

func (h *standInHub) Call(ctx context.Context, method string, parameters, result any) error {
	if h.refuses() {
		return nodelink.Errorf(nodelink.CodeForbidden, "the hub does not take %s from this computer", method)
	}
	if method == nodelink.MethodAgentLimitWanted {
		return h.tellLimit(result)
	}
	switch request := parameters.(type) {
	case nodelink.AgentAccounts:
		if h.accounts == nil {
			break
		}
		h.accounts <- request
		return nil
	case nodelink.AgentEvents:
		return h.store(request, result)
	case nodelink.AgentApproval:
		h.mutex.Lock()
		h.asked = append(h.asked, request)
		answer := h.answer
		h.mutex.Unlock()
		if answer == nil {
			<-ctx.Done()
			return ctx.Err()
		}
		decision, err := answer(request)
		if err != nil {
			return err
		}
		return convert(decision, result)
	case nodelink.AgentCrewAsk:
		if h.crew == nil {
			break
		}
		answer, err := h.crew(ctx, request)
		if err != nil {
			return err
		}
		return convert(answer, result)
	case nodelink.AgentSync:
		h.mutex.Lock()
		defer h.mutex.Unlock()
		h.reports = append(h.reports, request)
		return convert(nodelink.AgentSyncResult{Stop: h.unwanted, Forget: h.unneeded, Gone: h.deleted}, result)
	}
	return nodelink.Errorf(nodelink.CodeUnknownMethod, "%s is not supported here", method)
}

func (h *standInHub) tellLimit(result any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	switch {
	case h.limit == nil:
		return nodelink.Errorf(nodelink.CodeUnknownMethod, "the limit is not known here")
	case h.noLimit > 0:
		h.noLimit--
		return nodelink.Errorf(nodelink.CodeInternal, "the limit was not found")
	default:
		return convert(h.limit, result)
	}
}

type hubConnection struct {
	hub  *standInHub
	open context.Context
}

func (c *hubConnection) Call(ctx context.Context, method string, parameters, result any) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	defer context.AfterFunc(c.open, cancel)()
	err := c.hub.Call(ctx, method, parameters, result)
	if c.open.Err() != nil {
		return nodelink.ErrDisconnected
	}
	return err
}

func convert(value, result any) error {
	encoded, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, result)
}

func (h *standInHub) store(batch nodelink.AgentEvents, result any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if h.failing != nil {
		return h.failing
	}
	stored := h.events[batch.SessionID]
	for _, event := range batch.Events {
		if event.Number == int64(len(stored))+1 {
			stored = append(stored, event)
		}
	}
	h.events[batch.SessionID] = stored
	if h.forgetful {
		h.forgetful = false
		return nodelink.Errorf(nodelink.CodeInternal, "the answer was lost")
	}
	return convert(nodelink.AgentReceipt{LastEvent: int64(len(stored))}, result)
}

func (h *standInHub) set(change func()) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	change()
}

func (h *standInHub) received(sessionID string) []nodelink.AgentEvent {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return slices.Clone(h.events[sessionID])
}

func (h *standInHub) receivedOnce(holds func(event nodelink.AgentEvent) bool, sessionID string, from int) (events []nodelink.AgentEvent, next int) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	all := h.events[sessionID]
	if slices.ContainsFunc(all[from:], holds) {
		events = slices.Clone(all)
	}
	return events, len(all)
}

func (h *standInHub) requests() []nodelink.AgentApproval {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	return slices.Clone(h.asked)
}

func (h *standInHub) lastReport() (nodelink.AgentSync, bool) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	if len(h.reports) == 0 {
		return nodelink.AgentSync{}, false
	}
	return h.reports[len(h.reports)-1], true
}

type bench struct {
	t        *testing.T
	computer *agenttest.Computer
	executor *Executor
	hub      *standInHub
	log      *syncBuffer
	unlink   func()
}

func newBench(t *testing.T, computer *agenttest.Computer, change func(*Executor)) *bench {
	t.Helper()
	log := &syncBuffer{}
	logger := slog.New(slog.NewTextHandler(log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	executor := New(config.Node{AgentRoots: []string{computer.Root}}, logger)
	executor.locate = func(_ context.Context, name string) (string, error) {
		return filepath.Join(computer.Programs, name), nil
	}
	executor.locateGit = func(context.Context) (string, error) {
		path, err := exec.LookPath("git")
		if err != nil {
			return "", errNotInstalled
		}
		return path, nil
	}
	executor.locateGitHub = func(context.Context) (string, error) {
		path, err := exec.LookPath(computer.Program(gitHubName))
		if err != nil {
			return "", errNotInstalled
		}
		return path, nil
	}
	executor.stateDirectory = filepath.Join(computer.Home, "state")
	executor.homeOf = func(provider string) (string, error) { return filepath.Join(computer.Home, provider), nil }
	executor.skillPlaces = func() (skills.Places, error) { return skills.PlacesIn(computer.Home), nil }
	executor.cachePlaces = leftovers.Surroundings{Home: computer.Home, Variable: func(string) string { return "" }}.Caches
	executor.turnLimits = turnLimits{prompt: time.Minute, snapshot: time.Minute}
	executor.options.patience = time.Minute
	hub := newStandInHub()
	executor.fetch, executor.upload = hub.contents.fetch, hub.contents.take
	executor.pageShelves = func() []string { return []string{filepath.Join(computer.Home, pagesFolder)} }
	if change != nil {
		change(executor)
	}
	if err := executor.Available(t.Context()); err != nil {
		t.Fatal(err)
	}
	b := &bench{t: t, computer: computer, executor: executor, hub: hub, log: log, unlink: func() {}}
	t.Cleanup(func() {
		b.unlink()
		executor.Close()
	})
	return b
}

func startBench(t *testing.T, change func(*Executor)) *bench {
	t.Helper()
	b := newBench(t, agenttest.Install(t), change)
	b.link()
	return b
}

func (b *bench) link() {
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		_ = b.executor.Run(ctx, &hubConnection{hub: b.hub, open: ctx})
	}()
	b.unlink = func() {
		cancel()
		until.Received(b.t, finished)
	}
}

func (b *bench) call(method string, parameters, result any) error {
	b.t.Helper()
	body, err := json.Marshal(parameters)
	if err != nil {
		b.t.Fatal(err)
	}
	answer, err := b.executor.Handlers(nil)[method](b.t.Context(), body, nil)
	if err != nil || result == nil {
		return err
	}
	return convert(answer, result)
}

func (b *bench) request(provider, folder, prompt string) nodelink.AgentStart {
	return nodelink.AgentStart{
		SessionID:      uuid.NewString(),
		Run:            1,
		Provider:       provider,
		Directory:      folder,
		Prompt:         prompt,
		ApprovalPolicy: policyAsk,
	}
}

func (b *bench) start(request nodelink.AgentStart) string {
	b.t.Helper()
	if err := b.call(nodelink.MethodAgentStart, request, nil); err != nil {
		b.t.Fatal(err)
	}
	return request.SessionID
}

func (b *bench) waitFor(sessionID, what string, holds func(event nodelink.AgentEvent) bool) []nodelink.AgentEvent {
	b.t.Helper()
	defer b.showsWhatCame(sessionID)
	var events []nodelink.AgentEvent
	looked := 0
	until.True(b.t, what, func() bool {
		events, looked = b.hub.receivedOnce(holds, sessionID, looked)
		return events != nil
	})
	return events
}

func (b *bench) showsWhatCame(sessionID string) {
	b.t.Helper()
	if b.t.Failed() {
		b.t.Logf("these events came: %s", jsonOf(b.t, b.hub.received(sessionID)))
	}
}

func (b *bench) waitForState(sessionID, state string) []nodelink.AgentEvent {
	b.t.Helper()
	return b.waitFor(sessionID, "state "+state, func(event nodelink.AgentEvent) bool { return event.State == state })
}

func wantInOrder(t *testing.T, events []nodelink.AgentEvent) {
	t.Helper()
	for index, event := range events {
		if event.Number != int64(index)+1 {
			t.Fatalf("event %d has number %d", index, event.Number)
		}
	}
}

func latest(events []nodelink.AgentEvent) nodelink.AgentEvent {
	for _, event := range slices.Backward(events) {
		if event.Running == nil && event.Acting == nil {
			return event
		}
	}
	return nodelink.AgentEvent{}
}

func outline(events []nodelink.AgentEvent) []string {
	var lines []string
	for _, event := range events {
		switch {
		case event.State != "":
			lines = append(lines, "state "+event.State)
		case event.Kind != "state":
			lines = append(lines, event.Kind+" "+event.Tool+event.Text)
		}
	}
	return lines
}

type syncBuffer struct {
	mutex   sync.Mutex
	written bytes.Buffer
}

func (b *syncBuffer) Write(received []byte) (int, error) {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.written.Write(received)
}

func (b *syncBuffer) String() string {
	b.mutex.Lock()
	defer b.mutex.Unlock()
	return b.written.String()
}

func soon(limit time.Duration) func(*Executor) {
	return func(executor *Executor) { executor.timing.answer = limit }
}
