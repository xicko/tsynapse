package terminals

import (
	"context"
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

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
			waitUntil(t, "the closing is recorded", func() bool { return len(log.entries()) == len(want) })
			if got := log.entries(); !slices.Equal(got, want) {
				t.Fatalf("recorded %q, want %q", got, want)
			}
		})
	}
}
