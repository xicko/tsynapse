package push

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/push/store"
)

func (h *harness) changeWhileWaiting(t *testing.T, change func()) {
	t.Helper()
	var first sync.Once
	h.fcm.answer = func(fcmMessage, int) reply {
		answer := reply{status: http.StatusOK}
		first.Do(func() {
			change()
			answer.status = http.StatusServiceUnavailable
		})
		return answer
	}
	h.push(t, core.Message{Title: "One"})
	h.push(t, core.Message{Title: "Two"})
	h.start(t)
	h.finish(t)
}

func TestWaitingMessagesStopWhenTheDeviceMayNoLongerGetThem(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*testing.T, *harness){
		"it deleted its token": func(t *testing.T, running *harness) {
			api := coretest.Serve(t, running.Service, coretest.Caller)
			if code := api.Delete("/devices/n1/push-tokens/fcm").Code; code != http.StatusNoContent {
				t.Errorf("status = %d", code)
			}
		},
		"it left the tailnet": func(t *testing.T, running *harness) {
			_, err := running.dependencies.Database.Exec(context.Background(),
				"INSERT INTO devices (id, name, hostname, os, addresses, online, removed_at) VALUES ('n1', 'd', 'd', 'android', '{}', false, now())")
			if err != nil {
				t.Error(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.register(t, map[string]string{"n1": "phone"})
			running.changeWhileWaiting(t, func() { change(t, running) })

			wantTokens(t, running.fcm.tokens(), "phone")
			logged := running.logs.String()
			dropped := strings.Count(logged, "dropped a push message")
			if dropped == 0 || dropped != strings.Count(logged, errNoToken.Error()) {
				t.Fatalf("logged %s", logged)
			}
		})
	}
}

func TestWaitingMessagesFollowARenewedToken(t *testing.T) {
	t.Parallel()
	running := newHarness(t)
	running.register(t, map[string]string{"n1": "old"})
	running.changeWhileWaiting(t, func() {
		if err := running.saveToken(context.Background(), notificationToken("n1", "renewed")); err != nil {
			t.Error(err)
		}
	})

	wantTokens(t, running.fcm.tokens(), "old", "renewed", "renewed")
	if logged := running.logs.String(); logged != "" {
		t.Fatalf("logged %s", logged)
	}
}

type flakyDatabase struct {
	store.DBTX
	queries int
	failing int
}

func (f *flakyDatabase) Query(ctx context.Context, query string, arguments ...any) (pgx.Rows, error) {
	f.queries++
	if f.queries == f.failing {
		return nil, errors.New("the connection is gone")
	}
	return f.DBTX.Query(ctx, query, arguments...)
}

func TestAMessageSurvivesAShortDatabaseFailure(t *testing.T) {
	t.Parallel()
	for name, failing := range map[string]int{"while the devices are listed": 1, "before the first attempt": 2} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			running := newHarness(t)
			running.register(t, map[string]string{"n1": "phone"})
			database := &flakyDatabase{DBTX: running.dependencies.Database, failing: failing}
			running.queries = store.New(database)
			running.push(t, core.Message{Title: "Hello"})
			running.start(t)
			running.finish(t)

			wantTokens(t, running.fcm.tokens(), "phone")
			if database.queries != 3 {
				t.Fatalf("the database was read %d times", database.queries)
			}
		})
	}
}
