package push

import (
	"context"
	"log/slog"
	"net/netip"
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
)

var quickPace = pace{
	attempts:     4,
	firstDelay:   5 * time.Millisecond,
	longestDelay: 5 * time.Second,
	mostPatience: 10 * time.Second,
	storeDelay:   5 * time.Millisecond,
	timeout:      5 * time.Second,
	lastOrders:   20 * time.Millisecond,
	drain:        5 * time.Second,
	withdrawals:  10 * time.Millisecond,
	nudges:       50 * time.Millisecond,
	untilAway:    100 * time.Millisecond,
}

type harness struct {
	*Service
	fcm      *fakeFCM
	ntfy     *fakeNtfy
	bark     *fakeBark
	logs     *logBuffer
	cancel   context.CancelFunc
	finished chan error
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	made := &harness{fcm: newFakeFCM(t), ntfy: newFakeNtfy(t), bark: newFakeBark(t), logs: &logBuffer{}}
	fixture := coretest.New(databasetest.New(t))
	fixture.Dependencies.Logger = slog.New(slog.NewJSONHandler(made.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	fixture.Dependencies.Config = config.Hub{FCMCredentialsFile: made.fcm.credentials(t, nil)}
	made.Service = New(fixture.Dependencies)
	made.fcmAddress = made.fcm.server.URL
	made.pace = quickPace
	made.isRefused = func(netip.Addr) bool { return false }
	return made
}

func (h *harness) useNtfy() {
	h.dependencies.Config.NtfyURL = h.ntfy.server.URL
	h.dependencies.Config.NtfyTopic = fakeTopic
	h.dependencies.Config.NtfyToken = "ntfy-secret"
}

func (h *harness) start(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	h.cancel = cancel
	h.finished = make(chan error, 1)
	go func() { h.finished <- h.Run(ctx) }()
	t.Cleanup(cancel)
}

func (h *harness) finish(t *testing.T) {
	t.Helper()
	h.cancel()
	select {
	case err := <-h.finished:
		if err != nil {
			t.Fatalf("Run() = %v", err)
		}
	case <-time.After(time.Minute):
		t.Fatal("Run() did not stop")
	}
}

func (h *harness) register(t *testing.T, tokens map[string]string) {
	t.Helper()
	register(t, h.Service, tokens)
}

func (h *harness) push(t *testing.T, message core.Message) {
	t.Helper()
	if err := h.Send(t.Context(), message); err != nil {
		t.Fatal(err)
	}
}

func eventually(t *testing.T, what string, reached func() bool) {
	t.Helper()
	deadline := time.Now().Add(time.Minute)
	for !reached() {
		if time.Now().After(deadline) {
			t.Fatalf("%s never happened", what)
		}
		time.Sleep(2 * time.Millisecond)
	}
}

func wantTokens(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("sent to %v, want %v", got, want)
	}
}
