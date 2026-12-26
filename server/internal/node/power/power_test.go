package power

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"reflect"
	"slices"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type fakeComputer struct {
	mutex   sync.Mutex
	offer   nodelink.PowerOffer
	refusal error
	block   chan struct{}
	started []nodelink.PowerChange
}

func (c *fakeComputer) Look(context.Context) nodelink.PowerOffer {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return c.offer
}

func (c *fakeComputer) Start(_ context.Context, change nodelink.PowerChange) error {
	c.mutex.Lock()
	c.started = append(c.started, change)
	refusal, block := c.refusal, c.block
	c.mutex.Unlock()
	if block != nil {
		<-block
	}
	return refusal
}

func (c *fakeComputer) did() []nodelink.PowerChange {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return slices.Clone(c.started)
}

type heardCall struct {
	method     string
	parameters any
}

type fakeHub struct {
	mutex  sync.Mutex
	answer error
	calls  []heardCall
}

func (h *fakeHub) Call(_ context.Context, method string, parameters, _ any) error {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.calls = append(h.calls, heardCall{method, parameters})
	return h.answer
}

func (h *fakeHub) answerWith(answer error) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	h.answer = answer
}

func (h *fakeHub) take() []heardCall {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	taken := h.calls
	h.calls = nil
	return taken
}

func everything() nodelink.PowerOffer {
	return offerOf(true, nil)
}

type desk struct {
	computer *fakeComputer
	hub      *fakeHub
	executor *Executor
}

func newDesk() *desk {
	computer := &fakeComputer{offer: everything()}
	return &desk{computer: computer, hub: &fakeHub{}, executor: newExecutor(computer, slog.New(slog.DiscardHandler))}
}

func (d *desk) ask(t *testing.T, change any) error {
	t.Helper()
	body, err := json.Marshal(change)
	if err != nil {
		t.Fatal(err)
	}
	_, err = d.executor.Handlers(d.hub)[nodelink.MethodPowerChange](t.Context(), body, nil)
	return err
}

func pass(duration time.Duration) {
	until.StillAfter(duration)
}

func TestTheAnswerComesBeforeTheComputerLeaves(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newDesk()
		for _, asked := range []nodelink.PowerChange{
			{Action: nodelink.PowerSleep},
			{Action: nodelink.PowerShutDown},
			{Action: nodelink.PowerRestart, Force: true},
		} {
			desk.computer.started = nil
			if err := desk.ask(t, asked); err != nil {
				t.Fatalf("%+v = %v", asked, err)
			}
			synctest.Wait()
			if did := desk.computer.did(); len(did) != 0 {
				t.Fatalf("%+v began before the answer was out", did)
			}
			pass(leadTime)
			if did := desk.computer.did(); !slices.Equal(did, []nodelink.PowerChange{asked}) {
				t.Fatalf("began %+v, want %+v", did, asked)
			}
		}
		if told := desk.hub.take(); len(told) != 0 {
			t.Fatalf("a change that worked was told as %+v", told)
		}
	})
}

func TestARepeatedChangeBeginsOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newDesk()
		desk.computer.block = make(chan struct{})
		sleep := nodelink.PowerChange{Action: nodelink.PowerSleep}
		for range 3 {
			if err := desk.ask(t, sleep); err != nil {
				t.Fatal(err)
			}
			pass(leadTime)
		}
		if err := desk.ask(t, nodelink.PowerChange{Action: nodelink.PowerRestart}); !nodelink.HasCode(err, nodelink.CodeUnavailable) {
			t.Fatalf("another change in between = %v", err)
		}
		if did := desk.computer.did(); len(did) != 1 {
			t.Fatalf("began %+v", did)
		}
		close(desk.computer.block)
		synctest.Wait()
		if err := desk.ask(t, sleep); err != nil {
			t.Fatal(err)
		}
		pass(leadTime)
		if did := desk.computer.did(); len(did) != 2 {
			t.Fatalf("after it woke, it began %+v", did)
		}
	})
}

func TestTheHubHearsWhyAChangeFailed(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newDesk()
		for _, test := range []struct {
			refusal error
			blocked bool
		}{
			{blockedError{reason: "stopped by an editor"}, true},
			{errors.New("no such right"), false},
		} {
			desk.computer.refusal = test.refusal
			if err := desk.ask(t, nodelink.PowerChange{Action: nodelink.PowerShutDown}); err != nil {
				t.Fatal(err)
			}
			pass(leadTime)
			want := []heardCall{{nodelink.MethodPowerFailed, nodelink.PowerFailed{Action: nodelink.PowerShutDown, Reason: test.refusal.Error(), Blocked: test.blocked}}}
			if told := desk.hub.take(); !reflect.DeepEqual(told, want) {
				t.Fatalf("told %+v, want %+v", told, want)
			}
		}
	})
}

func TestALockIsAnsweredWhenItIsDone(t *testing.T) {
	t.Parallel()
	desk := newDesk()
	lock := nodelink.PowerChange{Action: nodelink.PowerLock}
	if err := desk.ask(t, lock); err != nil {
		t.Fatal(err)
	}
	if did := desk.computer.did(); !slices.Equal(did, []nodelink.PowerChange{lock}) {
		t.Fatalf("began %+v", did)
	}
	desk.computer.refusal = errNotConfirmed
	if err := desk.ask(t, lock); !nodelink.HasCode(err, nodelink.CodeUnavailable) || err.Error() == "" {
		t.Fatalf("a lock that did not work = %v", err)
	}
}

func TestWhatTheComputerCannotDoIsRefused(t *testing.T) {
	t.Parallel()
	desk := newDesk()
	desk.computer.offer = offerOf(false, map[nodelink.PowerAction]error{nodelink.PowerRestart: errMacAsks})
	for name, test := range map[string]struct {
		asked any
		code  nodelink.Code
	}{
		"missing":          {nodelink.PowerChange{Action: nodelink.PowerRestart}, nodelink.CodeUnavailable},
		"without force":    {nodelink.PowerChange{Action: nodelink.PowerShutDown, Force: true}, nodelink.CodeUnavailable},
		"unknown":          {nodelink.PowerChange{Action: "explode"}, nodelink.CodeInvalid},
		"a forced sleep":   {nodelink.PowerChange{Action: nodelink.PowerSleep, Force: true}, nodelink.CodeInvalid},
		"not a change":     {"sleep", nodelink.CodeInvalid},
		"without anything": {struct{}{}, nodelink.CodeInvalid},
	} {
		if err := desk.ask(t, test.asked); !nodelink.HasCode(err, test.code) {
			t.Errorf("%s = %v, want %s", name, err, test.code)
		}
	}
	if did := desk.computer.did(); len(did) != 0 {
		t.Fatalf("began %+v", did)
	}
}

func TestNothingBeginsAfterTheCapabilityWasTurnedOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newDesk()
		if err := desk.ask(t, nodelink.PowerChange{Action: nodelink.PowerSleep}); err != nil {
			t.Fatal(err)
		}
		desk.executor.Close()
		desk.executor.Close()
		pass(time.Minute)
		if did := desk.computer.did(); len(did) != 0 {
			t.Fatalf("began %+v", did)
		}
	})
}

func TestTheHubHearsWhatIsPossibleWhenItChanges(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		desk := newDesk()
		ctx, leave := context.WithCancel(t.Context())
		ended := make(chan error, 1)
		go func() { ended <- desk.executor.Run(ctx, desk.hub) }()
		pass(10 * lookInterval)
		if told := desk.hub.take(); len(told) != 1 || !reflect.DeepEqual(told[0], heardCall{nodelink.MethodPowerOffer, everything()}) {
			t.Fatalf("told %+v", told)
		}
		desk.computer.mutex.Lock()
		desk.computer.offer = offerOf(true, map[nodelink.PowerAction]error{nodelink.PowerLock: errNobody})
		desk.computer.mutex.Unlock()
		desk.hub.answerWith(errors.New("the hub is busy"))
		pass(lookInterval + retryInterval)
		desk.hub.answerWith(nil)
		pass(10 * lookInterval)
		if told := desk.hub.take(); len(told) < 2 || len(told) > 4 {
			t.Fatalf("told %d times", len(told))
		}
		leave()
		if err := <-ended; err != nil {
			t.Fatal(err)
		}
	})
}

func TestAnOlderHubIsAskedOnce(t *testing.T) {
	t.Parallel()
	desk := newDesk()
	desk.hub.answerWith(nodelink.Errorf(nodelink.CodeUnknownMethod, "power.offer is not supported here"))
	if err := desk.executor.Run(t.Context(), desk.hub); err != nil {
		t.Fatal(err)
	}
	if told := desk.hub.take(); len(told) != 1 {
		t.Fatalf("told %+v", told)
	}
}

func reasonFor(offer nodelink.PowerOffer, action nodelink.PowerAction) string {
	for _, missing := range offer.Missing {
		if missing.Action == action {
			return missing.Reason
		}
	}
	return ""
}
