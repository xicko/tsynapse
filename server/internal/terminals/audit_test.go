package terminals

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const theHub = "the hub"

type actorLog struct {
	mutex  sync.Mutex
	actors []string
}

func (l *actorLog) Record(ctx context.Context, action, _ string, _ core.Outcome) error {
	actor := theHub
	if caller, found := identity.FromContext(ctx); found {
		actor = caller.Login + " on " + caller.DeviceID
	}
	l.mutex.Lock()
	defer l.mutex.Unlock()
	l.actors = append(l.actors, action+" by "+actor)
	return ctx.Err()
}

func (l *actorLog) entries() []string {
	l.mutex.Lock()
	defer l.mutex.Unlock()
	return slices.Clone(l.actors)
}

func TestTheAuditLogNamesWhoClosedATerminal(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		end  func(*rig, Terminal, *shell)
		want string
	}{
		"another device": {func(rig *rig, opened Terminal, _ *shell) {
			rig.device = "laptop"
			rig.request(me, http.MethodDelete, "/terminals/"+opened.ID, nil, http.StatusNoContent)
		}, me + " on laptop"},
		"the timer": {func(*rig, Terminal, *shell) {}, theHub},
		"the shell": {func(_ *rig, _ Terminal, shell *shell) { shell.exit <- 0 }, theHub},
		"a lost node": {func(rig *rig, _ Terminal, _ *shell) {
			_ = rig.node.CloseNow()
		}, theHub},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			rig := newRig(t)
			log := &actorLog{}
			rig.service.dependencies.Audit = log
			rig.run(2*time.Second, defaultLimits.ping, defaultLimits.silence)
			rig.device = "phone"
			opened, shell := rig.open()
			testCase.end(rig, opened, shell)
			want := []string{openAction + " by " + me + " on phone", closeAction + " by " + testCase.want}
			until.True(t, "the closing is recorded", func() bool { return len(log.entries()) == len(want) })
			if got := log.entries(); !slices.Equal(got, want) {
				t.Fatalf("recorded %q, want %q", got, want)
			}
		})
	}
}

type slowToOpen struct {
	*actorLog
	asked chan struct{}
	goOn  chan struct{}
}

func (l slowToOpen) Record(ctx context.Context, action, target string, outcome core.Outcome) error {
	if action == openAction {
		close(l.asked)
		<-l.goOn
	}
	return l.actorLog.Record(ctx, action, target, outcome)
}

func TestATerminalIsRecordedAsOpenedBeforeItIsRecordedAsClosed(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	log := slowToOpen{actorLog: &actorLog{}, asked: make(chan struct{}), goOn: make(chan struct{})}
	rig.service.dependencies.Audit = log
	rig.run(time.Minute, defaultLimits.ping, defaultLimits.silence)
	rig.device = "phone"
	answered := make(chan struct{})
	go func() {
		defer close(answered)
		if status, _, answer, err := rig.call(t.Context(), me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}); err != nil || status != http.StatusCreated {
			t.Errorf("the terminal opened with %d %s, %v", status, answer, err)
		}
	}()
	until.Received(t, log.asked)
	until.Received(t, rig.shells).exit <- 0
	until.True(t, "the end is known", func() bool {
		all := rig.service.all()
		if len(all) != 1 {
			return false
		}
		all[0].mutex.Lock()
		defer all[0].mutex.Unlock()
		return all[0].ending != nil
	})
	time.Sleep(50 * time.Millisecond)
	if early := log.entries(); len(early) != 0 {
		t.Errorf("%q was recorded before the opening", early)
	}
	close(log.goOn)
	until.Received(t, answered)
	until.True(t, "both are recorded", func() bool { return len(log.entries()) == 2 })
	if got, want := log.entries(), []string{openAction + " by " + me + " on phone", closeAction + " by " + theHub}; !slices.Equal(got, want) {
		t.Fatalf("recorded %q, want %q", got, want)
	}
}
