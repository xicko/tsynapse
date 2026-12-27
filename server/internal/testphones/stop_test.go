package testphones

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheOwnerTakesThePhoneBackAtOnce(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	session, other := r.session("Shop"), r.session("Other")
	r.does(session, nodelink.PhoneTake, "")

	began := make(chan struct{})
	r.hands.set(func(hands *fakeHands) {
		hands.during = func(ctx context.Context) error {
			close(began)
			<-ctx.Done()
			return ctx.Err()
		}
	})
	stopped := make(chan error, 2)
	go func() {
		_, err := r.use(session, nodelink.PhoneOpen, `{"app":"`+app+`"}`)
		stopped <- err
	}()
	until.Received(t, began)
	go func() {
		_, err := r.use(session, nodelink.PhonePress, `{"key":"home"}`)
		stopped <- err
	}()
	r.clock.advance(time.Minute)
	coretest.WantStatus(t, r.desk.Delete("/test-phones/"+bench+"/use").Code, http.StatusNoContent)
	for range 2 {
		if err := until.Received(t, stopped); err == nil || !strings.Contains(err.Error(), "The owner took the phone back") {
			t.Fatalf("the step ended with %v", err)
		}
	}
	r.hands.set(func(hands *fakeHands) { hands.during = nil })
	if steps := strings.Join(r.hands.steps(), "\n"); strings.Contains(steps, "HOME") {
		t.Fatalf("the phone was touched after the owner took it: %s", steps)
	}

	r.refuses(session, nodelink.PhoneTake, "", "The owner took the phone back")
	r.refuses(other, nodelink.PhoneTake, "", "agents can have it in 10 minutes")
	if listed := r.listed(); listed[0].Use != nil || listed[0].RestsUntil == nil {
		t.Fatalf("the list = %+v", listed)
	}
	r.mark(bench)
	r.does(other, nodelink.PhoneTake, "")
	r.does(other, nodelink.PhoneGiveBack, "")

	r.refuses(session, nodelink.PhoneTake, "", "The owner took the phone back")
	r.clock.advance(time.Minute)
	r.users.change(session, func(user *core.PhoneUser) { user.SpokenAt = r.clock.read() })
	r.does(session, nodelink.PhoneTake, "")
}

func TestARestEndsByItself(t *testing.T) {
	t.Parallel()
	r := newRig(t)
	r.mark(bench)
	session, other := r.session("Shop"), r.session("Other")
	coretest.WantStatus(t, r.desk.Delete("/test-phones/"+bench+"/use").Code, http.StatusNoContent)
	r.does(session, nodelink.PhoneTake, "")
	coretest.WantStatus(t, r.desk.Delete("/test-phones/"+bench+"/use").Code, http.StatusNoContent)
	r.refuses(other, nodelink.PhoneTake, "", "the owner uses it")
	r.clock.advance(10 * time.Minute)
	r.does(other, nodelink.PhoneTake, "")
}
