package agents

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	workshop = "n7"
	attic    = "n8"
	instance = "first"
)

var phone = identity.Caller{Login: "me@example.com", DeviceID: "n2", DeviceName: "phone.example.ts.net"}

type bench struct {
	t       *testing.T
	fixture *coretest.Fixture
	service *Service
	laptop  humatest.TestAPI
	phone   humatest.TestAPI
	clock   *clock
	node    *scriptedNode

	patience   int64
	repeatable bool
}

type clock struct {
	mutex sync.Mutex
	now   time.Time
}

func (c *clock) read() time.Time {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.now
}

func (c *clock) advance(step time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.now = c.now.Add(step)
}

type scriptedNode struct {
	mutex    sync.Mutex
	started  []nodelink.AgentStart
	sent     []nodelink.AgentSend
	stopped  []nodelink.AgentStop
	forgot   []string
	older    bool
	startErr func(nodeID string) error
	sendErr  error
	stopErr  error
}

func (n *scriptedNode) handlers() map[string]coretest.NodeHandler {
	handlers := n.plainHandlers()
	if !n.older {
		handlers[nodelink.MethodAgentStartPlanned] = handlers[nodelink.MethodAgentStart]
		handlers[nodelink.MethodAgentStartAttached] = handlers[nodelink.MethodAgentStart]
		handlers[nodelink.MethodAgentSendAttached] = handlers[nodelink.MethodAgentSend]
		handlers[nodelink.MethodAgentSendNext] = handlers[nodelink.MethodAgentSend]
		handlers[nodelink.MethodAgentForget] = func(_ string, parameters any) (any, error) {
			request, _ := parameters.(nodelink.AgentForget)
			n.mutex.Lock()
			defer n.mutex.Unlock()
			n.forgot = append(n.forgot, request.SessionID)
			return nil, nil
		}
	}
	return handlers
}

func (n *scriptedNode) plainHandlers() map[string]coretest.NodeHandler {
	return map[string]coretest.NodeHandler{
		nodelink.MethodAgentStart: func(nodeID string, parameters any) (any, error) {
			request, _ := parameters.(nodelink.AgentStart)
			n.mutex.Lock()
			defer n.mutex.Unlock()
			n.started = append(n.started, request)
			if n.startErr != nil {
				if err := n.startErr(nodeID); err != nil {
					return nil, err
				}
			}
			return nodelink.AgentStarted{Instance: instance}, nil
		},
		nodelink.MethodAgentSend: func(_ string, parameters any) (any, error) {
			request, _ := parameters.(nodelink.AgentSend)
			n.mutex.Lock()
			defer n.mutex.Unlock()
			n.sent = append(n.sent, request)
			return nil, n.sendErr
		},
		nodelink.MethodAgentStop: func(_ string, parameters any) (any, error) {
			request, _ := parameters.(nodelink.AgentStop)
			n.mutex.Lock()
			defer n.mutex.Unlock()
			n.stopped = append(n.stopped, request)
			return nil, n.stopErr
		},
	}
}

func (n *scriptedNode) stops() []nodelink.AgentStop {
	n.mutex.Lock()
	defer n.mutex.Unlock()
	return slices.Clone(n.stopped)
}

func newBench(t *testing.T) *bench {
	t.Helper()
	fixture := coretest.New(databasetest.New(t))
	fixture.Devices.Items = []core.Device{{ID: workshop, Name: "workshop.example.ts.net"}}
	b := &bench{t: t, fixture: fixture, clock: &clock{now: time.Now().UTC().Truncate(time.Microsecond)}, node: &scriptedNode{}, patience: int64(nodelink.LongestAnswer / time.Second)}
	fixture.Dependencies.Now = b.clock.read
	fixture.Dependencies.Config.AllowedLogins = []string{phone.Login, coretest.Caller.Login}
	fixture.Contents.Directory = t.TempDir()
	fixture.Dependencies.Nodes = answeringNodes{fixture.Nodes}
	fixture.Nodes.Handlers = b.node.handlers()
	b.serve()
	return b
}

type answeringNodes struct {
	*coretest.Nodes
}

func (n answeringNodes) Call(ctx context.Context, nodeID, method string, parameters, result any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return n.Nodes.Call(ctx, nodeID, method, parameters, result)
}

func (b *bench) serve() {
	b.t.Helper()
	b.service = New(b.fixture.Dependencies)
	for _, nodeID := range []string{workshop, attic} {
		b.service.compared.Store(nodeID, true)
	}
	b.laptop = coretest.Serve(b.t, b.service, coretest.Caller)
	b.phone = coretest.Serve(b.t, b.service, phone)
}

func (b *bench) startOne() AgentSession {
	b.t.Helper()
	sessions := b.start(target(workshop))
	return sessions[0]
}

func target(nodeID string) map[string]any {
	return map[string]any{"nodeId": nodeID, "provider": "claude", "directory": "/work/app"}
}

func (b *bench) start(targets ...map[string]any) []AgentSession {
	b.t.Helper()
	response := b.laptop.Post("/agent-sessions", map[string]any{"prompt": "fix the private bug", "targets": targets})
	coretest.WantStatus(b.t, response.Code, http.StatusCreated)
	return coretest.Decode[AgentSessionList](b.t, response.Body.Bytes()).Items
}

func (b *bench) session(id string) AgentSession {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentSession](b.t, response.Body.Bytes())
}

func (b *bench) wantState(id, state string) AgentSession {
	b.t.Helper()
	session := b.session(id)
	if session.State != state {
		b.t.Fatalf("the session is %s (%s), want %s", session.State, session.Failure, state)
	}
	return session
}

func (b *bench) events(id string) []AgentEvent {
	b.t.Helper()
	response := b.phone.Get("/agent-sessions/" + id + "/events")
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	events := coretest.Decode[AgentEventList](b.t, response.Body.Bytes()).Items
	for index, event := range events {
		if event.Sequence != int64(index)+1 {
			b.t.Fatalf("event %d has the sequence %d", index, event.Sequence)
		}
	}
	return events
}

func outline(events []AgentEvent) []string {
	var lines []string
	for _, event := range events {
		lines = append(lines, fmt.Sprintf("%s %s", event.Kind, event.Text))
	}
	return lines
}

func (b *bench) link(ctx context.Context, nodeID, method string, parameters, result any) error {
	b.t.Helper()
	body, err := json.Marshal(parameters)
	if err != nil {
		b.t.Fatal(err)
	}
	answer, err := b.service.LinkHandlers(nodeID)[method](ctx, body, nil)
	if err != nil || result == nil {
		return err
	}
	encoded, err := json.Marshal(answer)
	if err != nil {
		b.t.Fatal(err)
	}
	return json.Unmarshal(encoded, result)
}

func (b *bench) deliver(id string, events ...nodelink.AgentEvent) int64 {
	b.t.Helper()
	var receipt nodelink.AgentReceipt
	if err := b.link(b.t.Context(), workshop, nodelink.MethodAgentEvents, nodelink.AgentEvents{SessionID: id, Events: events}, &receipt); err != nil {
		b.t.Fatal(err)
	}
	return receipt.LastEvent
}

func state(number, run int64, state string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: run, Kind: "state", State: state, ResumeToken: "token"}
}

func said(number int64, text string) nodelink.AgentEvent {
	return nodelink.AgentEvent{Number: number, Run: 1, Kind: "message", Text: text}
}

type pendingAsk struct {
	id     string
	result chan nodelink.AgentDecision
	failed chan error
	cancel context.CancelFunc
}

func (b *bench) ask(sessionID string) *pendingAsk {
	b.t.Helper()
	id, err := uuid.NewV7()
	if err != nil {
		b.t.Fatal(err)
	}
	asked := b.askAgain(sessionID, id.String())
	b.eventually("the request is pushed", func() bool {
		return slices.ContainsFunc(b.fixture.Push.Sent(), func(message core.Message) bool { return message.Data["approvalId"] == asked.id })
	})
	return asked
}

func (b *bench) askAgain(sessionID, approvalID string) *pendingAsk {
	b.t.Helper()
	return b.askFor(nodelink.AgentApproval{
		ID: approvalID, SessionID: sessionID, Run: 1, Tool: "Bash", Summary: "command: rm -rf secret-build", AnswerSeconds: b.patience, Repeatable: b.repeatable,
	})
}

func (b *bench) askFor(request nodelink.AgentApproval) *pendingAsk {
	b.t.Helper()
	ctx, cancel := context.WithCancel(b.t.Context())
	asked := &pendingAsk{id: request.ID, result: make(chan nodelink.AgentDecision, 1), failed: make(chan error, 1), cancel: cancel}
	b.t.Cleanup(cancel)
	go func() {
		var decision nodelink.AgentDecision
		err := b.link(ctx, workshop, nodelink.MethodAgentApproval, request, &decision)
		if err != nil {
			asked.failed <- err
			return
		}
		asked.result <- decision
	}()
	b.eventually("the request is stored", func() bool {
		return b.phone.Get("/agent-approvals").Code == http.StatusOK && slices.ContainsFunc(b.approvals(""), func(approval AgentApproval) bool { return approval.ID == request.ID })
	})
	return asked
}

func (b *bench) approval(id string) AgentApproval {
	b.t.Helper()
	response := b.phone.Get("/agent-approvals/" + id)
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[AgentApproval](b.t, response.Body.Bytes())
}

func (b *bench) approvals(status string) []AgentApproval {
	b.t.Helper()
	response := b.phone.Get("/agent-approvals?status=" + status)
	if status == "" {
		response = b.phone.Get("/agent-approvals")
	}
	coretest.WantStatus(b.t, response.Code, http.StatusOK)
	return coretest.Decode[core.Page[AgentApproval]](b.t, response.Body.Bytes()).Items
}

func (b *bench) eventually(what string, holds func() bool) {
	b.t.Helper()
	deadline := time.Now().Add(time.Minute)
	for !holds() {
		if time.Now().After(deadline) {
			b.t.Fatalf("timed out waiting: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func (a *pendingAsk) wait(t *testing.T) nodelink.AgentDecision {
	t.Helper()
	select {
	case decision := <-a.result:
		return decision
	case err := <-a.failed:
		t.Fatalf("the request failed: %v", err)
	case <-time.After(time.Minute):
		t.Fatal("the request got no answer")
	}
	return nodelink.AgentDecision{}
}

func (a *pendingAsk) waitForLoss(t *testing.T) {
	t.Helper()
	select {
	case decision := <-a.result:
		t.Fatalf("a lost computer received %+v", decision)
	case err := <-a.failed:
		if err == nil {
			t.Fatal("the request ended without a reason")
		}
	case <-time.After(time.Minute):
		t.Fatal("the request still waits")
	}
}

func (b *bench) decide(api humatest.TestAPI, approvalID, decision, reason string) int {
	b.t.Helper()
	return api.Post("/agent-approvals/"+approvalID+"/decision", map[string]any{"decision": decision, "reason": reason}).Code
}

func refusedWith(err error, code nodelink.Code) bool {
	var refused *nodelink.Error
	return errors.As(err, &refused) && refused.Code == code
}
