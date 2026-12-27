package terminals

import (
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
)

func (r *rig) discardShells() {
	go func() {
		for {
			select {
			case <-r.shells:
			case <-r.t.Context().Done():
				return
			}
		}
	}()
}

func TestALoginCannotHoldTooManyTerminals(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	rig.discardShells()
	body := map[string]any{"nodeId": nodeID}

	var opened, refused atomic.Int64
	var group sync.WaitGroup
	for range terminalsPerLogin + 8 {
		group.Go(func() {
			status, _, answer, err := rig.call(t.Context(), me, http.MethodPost, "/terminals", body)
			switch {
			case err == nil && status == http.StatusCreated:
				opened.Add(1)
			case err == nil && status == http.StatusConflict && strings.Contains(string(answer), "close one first"):
				refused.Add(1)
			default:
				t.Errorf("open = %d %s, %v", status, answer, err)
			}
		})
	}
	group.Wait()
	if opened.Load() != terminalsPerLogin || refused.Load() != 8 {
		t.Fatalf("%d terminals were opened and %d refused, want %d and 8", opened.Load(), refused.Load(), terminalsPerLogin)
	}
	audits := 0
	for _, entry := range rig.fixture.Audit.Entries() {
		if entry == audited(openAction, core.Refused) {
			audits++
		}
	}
	if audits != 8 {
		t.Fatalf("%d refusals were recorded, want 8", audits)
	}

	rig.request(stranger, http.MethodPost, "/terminals", body, http.StatusCreated)
	for _, id := range rig.list(me)[:2] {
		rig.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
		rig.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNotFound)
	}
	rig.request(me, http.MethodPost, "/terminals", body, http.StatusCreated)
	rig.request(me, http.MethodPost, "/terminals", body, http.StatusCreated)
	rig.request(me, http.MethodPost, "/terminals", body, http.StatusConflict)
}

func TestTerminalsThatNeverOpenedOrEndedDoNotCount(t *testing.T) {
	t.Parallel()
	rig := newRig(t)
	for range terminalsPerLogin + 1 {
		rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID, "directory": "/missing"}, http.StatusUnprocessableEntity)
	}
	for range terminalsPerLogin + 1 {
		answer := rig.request(me, http.MethodPost, "/terminals", map[string]any{"nodeId": nodeID}, http.StatusCreated)
		until.Received(t, rig.shells).exit <- 0
		rig.join(coretest.Decode[Terminal](t, answer).ID).wantExit(0)
		until.True(t, "the ended terminal is gone", func() bool { return len(rig.list(me)) == 0 })
	}
	rig.wantNothingHeld()

	opened, _ := rig.open()
	found, err := rig.service.find(t.Context(), me, opened.ID)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		rig.service.forget(found)
	}
	rig.wantNothingHeld()
}

func (r *rig) wantNothingHeld() {
	r.t.Helper()
	r.service.mutex.Lock()
	defer r.service.mutex.Unlock()
	if len(r.service.held) != 0 {
		r.t.Fatalf("held = %v after every terminal ended", r.service.held)
	}
}
