package terminals

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func (r *rig) openAgain(login string, body map[string]any) string {
	r.t.Helper()
	answer := r.request(login, http.MethodPost, "/terminals", body, http.StatusCreated)
	return coretest.Decode[Terminal](r.t, answer).ID
}

func TestTheSameKeyOpensOneTerminal(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.key = "request-1"
	body := map[string]any{"nodeId": nodeID, "directory": "~/work"}
	first := rig.openAgain(me, body)
	if again := rig.openAgain(me, body); again != first {
		t.Fatalf("the same key opened %s and %s", first, again)
	}
	for _, another := range []map[string]any{{"nodeId": nodeID}, {"nodeId": "node-2", "directory": "~/work"}, {"deviceId": "phone"}} {
		rig.request(me, http.MethodPost, "/terminals", another, http.StatusConflict)
	}
	if got := rig.list(me); !slices.Equal(got, []string{first}) {
		t.Fatalf("list = %v, want only %s", got, first)
	}
	rig.wantAudit(audited(openAction, core.Succeeded))

	if foreign := rig.openAgain(stranger, body); foreign == first {
		t.Fatal("a stranger got a terminal with the key of somebody else")
	}
	rig.key = "request-2"
	if other := rig.openAgain(me, body); other == first {
		t.Fatal("another key got the same terminal")
	}
}

func TestARequestThatComesAgainWhileTheFirstOneStillOpens(t *testing.T) {
	t.Parallel()
	asked, ready := make(chan struct{}, 2), make(chan struct{})
	rig := &rig{t: t, shells: make(chan *shell, 16), key: "request-1"}
	rig.build(map[string]nodelink.Handler{
		nodelink.MethodTerminalOpen: func(ctx context.Context, body json.RawMessage, stream *nodelink.Stream) (any, error) {
			asked <- struct{}{}
			select {
			case <-ready:
				return rig.serveShell(ctx, body, stream)
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		},
	})
	body := map[string]any{"nodeId": nodeID}
	leaving, leave := context.WithCancel(t.Context())
	left := make(chan error, 1)
	go func() {
		_, _, _, err := rig.call(leaving, me, http.MethodPost, "/terminals", body)
		left <- err
	}()
	until.Received(t, asked)
	leave()
	if err := until.Received(t, left); err == nil {
		t.Fatal("the first request got an answer")
	}
	close(ready)
	again := rig.openAgain(me, body)
	until.Received(t, rig.shells).wantOpen(t)
	if got := rig.list(me); !slices.Equal(got, []string{again}) || len(asked) != 0 {
		t.Fatalf("list = %v and %d more requests to the node, want only %s", got, len(asked), again)
	}
}

func TestAKeyThatOpenedNothingCanBeUsedAgain(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.key = "request-1"
	rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "directory": "/missing"}, http.StatusUnprocessableEntity)
	rig.openAgain(me, map[string]any{"nodeId": nodeID})
}
