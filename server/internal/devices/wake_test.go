package devices

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

const serverMAC = "00:00:5e:00:53:01"

type sentWakes struct {
	mutex sync.Mutex
	sent  []string
}

func (s *sentWakes) add(nodeID, address string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.sent = append(s.sent, nodeID+" "+address)
}

func (s *sentWakes) take() []string {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	taken := s.sent
	s.sent = nil
	slices.Sort(taken)
	return taken
}

func newWakeBench(t *testing.T, failures map[string]error) (*bench, *sentWakes) {
	t.Helper()
	bench := newBench(t, phone(), offline(server()))
	wakes := &sentWakes{}
	bench.Nodes.Capable = map[nodelink.Capability][]string{nodelink.CapabilityWake: {laptopID, phoneID}}
	bench.Nodes.Handlers[nodelink.MethodWakeSend] = func(nodeID string, parameters any) (any, error) {
		wakes.add(nodeID, parameters.(nodelink.WakeSend).MACAddress)
		return nil, failures[nodeID]
	}
	bench.change(serverID, map[string]any{"macAddress": serverMAC})
	return bench, wakes
}

func (b *bench) wake(status int) {
	b.t.Helper()
	coretest.WantStatus(b.t, b.api.Post("/devices/"+serverID+"/wake").Code, status)
}

func (b *bench) wantAudit(outcomes ...core.Outcome) {
	b.t.Helper()
	var want []coretest.AuditEntry
	for _, outcome := range outcomes {
		want = append(want, coretest.AuditEntry{Action: "device.wake", Target: serverID, Outcome: outcome})
	}
	if got := b.Audit.Entries(); !slices.Equal(got, want) {
		b.t.Fatalf("audit = %v, want %v", got, want)
	}
}

func TestWakeSendsFromEveryNode(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	bench.wake(http.StatusAccepted)
	if got := wakes.take(); !slices.Equal(got, []string{laptopID + " " + serverMAC, phoneID + " " + serverMAC}) {
		t.Fatalf("sent = %q", got)
	}
	bench.wantAudit(core.Succeeded)
}

func TestWakeRefusals(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)

	bench.Settings.Values.WakeEnabled = false
	bench.wake(http.StatusForbidden)
	bench.Settings.Values.WakeEnabled = true

	bench.change(serverID, map[string]any{"macAddress": ""})
	bench.wake(http.StatusUnprocessableEntity)
	bench.change(serverID, map[string]any{"macAddress": serverMAC})

	capable := bench.Nodes.Capable
	bench.Nodes.Capable = nil
	bench.wake(http.StatusServiceUnavailable)
	bench.Nodes.Capable = capable
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("a refused wake sent %q", got)
	}

	bench.wake(http.StatusAccepted)
	wakes.take()
	bench.wake(http.StatusTooManyRequests)
	if got := wakes.take(); len(got) != 0 {
		t.Fatalf("a repeated wake sent %q", got)
	}
	bench.wantAudit(core.Refused, core.Refused, core.Failed, core.Succeeded, core.Refused)
}

func TestWakeRestsForAMinutePerDevice(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, nil)
	bench.change(phoneID, map[string]any{"macAddress": "00:00:5e:00:53:02"})
	bench.wake(http.StatusAccepted)
	coretest.WantStatus(t, bench.api.Post("/devices/"+phoneID+"/wake").Code, http.StatusAccepted)

	bench.clock.advance(59 * time.Second)
	bench.wake(http.StatusTooManyRequests)
	bench.start()
	bench.wake(http.StatusTooManyRequests)
	bench.clock.advance(time.Second)
	bench.wake(http.StatusAccepted)
	bench.wake(http.StatusTooManyRequests)
}

func TestRacingWakesSendOnce(t *testing.T) {
	t.Parallel()
	bench, wakes := newWakeBench(t, nil)
	codes := make([]int, 10)
	var group sync.WaitGroup
	for index := range codes {
		group.Go(func() { codes[index] = bench.api.Post("/devices/" + serverID + "/wake").Code })
	}
	group.Wait()
	slices.Sort(codes)
	if codes[0] != http.StatusAccepted || codes[1] != http.StatusTooManyRequests || codes[9] != http.StatusTooManyRequests {
		t.Fatalf("codes = %v", codes)
	}
	if got := wakes.take(); len(got) != 2 {
		t.Fatalf("sent = %q", got)
	}
}

func TestWakeSucceedsWhenOneNodeDoes(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, map[string]error{laptopID: nodelink.ErrDisconnected})
	var log strings.Builder
	bench.service.dependencies.Logger = slog.New(slog.NewTextHandler(&log, nil))
	bench.wake(http.StatusAccepted)
	bench.wantAudit(core.Succeeded)
	if got := log.String(); strings.Count(got, "\n") != 1 || !strings.Contains(got, "node="+laptopID) {
		t.Fatalf("log = %q, want the node that failed", got)
	}
}

func TestWakeFailsWhenEveryNodeDoes(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		err  error
		want int
	}{
		"disconnected": {nodelink.ErrDisconnected, http.StatusServiceUnavailable},
		"no network":   {nodelink.Errorf(nodelink.CodeUnavailable, "no network"), http.StatusServiceUnavailable},
		"broken":       {nodelink.Errorf(nodelink.CodeInternal, "failed"), http.StatusBadGateway},
		"too slow":     {context.DeadlineExceeded, http.StatusGatewayTimeout},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			bench, _ := newWakeBench(t, map[string]error{laptopID: test.err, phoneID: test.err})
			var log strings.Builder
			bench.service.dependencies.Logger = slog.New(slog.NewTextHandler(&log, nil))
			bench.wake(test.want)
			if log.Len() != 0 {
				t.Errorf("a returned error was also logged: %s", log.String())
			}
			bench.wake(test.want)
			bench.wantAudit(core.Failed, core.Failed)
			if attempt := bench.device(serverID).LastWake; attempt != nil {
				t.Errorf("a wake that was not sent is shown as %+v", attempt)
			}
		})
	}
}

type waitingNodes struct {
	*coretest.Nodes
	started  chan struct{}
	release  chan struct{}
	deadline bool
	err      error
}

func (w *waitingNodes) Call(ctx context.Context, _, _ string, _, _ any) error {
	_, w.deadline = ctx.Deadline()
	close(w.started)
	<-w.release
	w.err = ctx.Err()
	return w.err
}

func TestAWakeOutlivesTheRequest(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, nil)
	bench.Nodes.Capable[nodelink.CapabilityWake] = []string{laptopID}
	nodes := &waitingNodes{Nodes: bench.Nodes, started: make(chan struct{}), release: make(chan struct{})}
	bench.service.dependencies.Nodes = nodes

	ctx, leave := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- bench.service.Wake(ctx, serverID) }()
	until.Received(t, nodes.started)
	leave()
	close(nodes.release)
	if err := until.Received(t, finished); err != nil || nodes.err != nil {
		t.Fatalf("wake = %v, the node saw %v", err, nodes.err)
	}
	if !nodes.deadline {
		t.Error("a silent node could hold the request forever")
	}
	bench.wantAudit(core.Succeeded)
}

type brokenAudit struct{}

func (brokenAudit) Record(context.Context, string, string, core.Outcome) error {
	return errors.New("the database is gone")
}

func TestAWakeIsNotUndoneByTheAuditLog(t *testing.T) {
	t.Parallel()
	bench, _ := newWakeBench(t, nil)
	bench.service.dependencies.Audit = brokenAudit{}
	bench.wake(http.StatusAccepted)
}
