package testphones

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestWhatASessionLeftOnAPhoneIsEndedWithItsUse(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	ended := make(chan string, 1)
	r.service.TellEnded(func(_ context.Context, sessionID uuid.UUID, deviceID string) {
		ended <- sessionID.String() + " " + deviceID
	})
	session, other := r.session("Shop"), r.session("Other")
	holds := func(sessionID uuid.UUID, deviceID string) bool {
		t.Helper()
		isHeld, err := r.service.Holds(t.Context(), sessionID, deviceID)
		if err != nil {
			t.Fatal(err)
		}
		return isHeld
	}
	r.does(session, nodelink.PhoneTake, "")
	if !holds(session, bench) || holds(session, tablet) || holds(other, bench) {
		t.Fatal("the wrong session holds the phone")
	}
	r.does(session, nodelink.PhoneGiveBack, "")
	if got := until.Received(t, ended); got != session.String()+" "+bench {
		t.Errorf("ended is %q", got)
	}
	if holds(session, bench) {
		t.Error("a phone that was given back is still held")
	}
	r.does(session, nodelink.PhoneTake, "")
	coretest.WantStatus(t, r.desk.Delete("/test-phones/"+bench).Code, http.StatusNoContent)
	if got := until.Received(t, ended); got != session.String()+" "+bench {
		t.Errorf("after a no of the owner, ended is %q", got)
	}
}
