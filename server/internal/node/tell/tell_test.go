package tell

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

func TestASecretInTheCommandIsNotTold(t *testing.T) {
	t.Parallel()
	for _, step := range []struct {
		arguments []string
		want      string
	}{
		{[]string{"/usr/bin/make", "test"}, "make test"},
		{[]string{"pnpm", "--filter", "web", "build"}, "pnpm --filter web build"},
		{[]string{"go", "test", "./internal/node/...", "-run", "TestSendPutsFilesOnTheHub"}, "go test ./internal/node/... -run TestSendPutsFilesOnTheHub"},
		{[]string{"deploy", "--token", "ghp_" + strings.Repeat("aB3dE6gH9", 4)}, "deploy"},
		{[]string{"login", "password: Tr0ub4dor&3"}, "login"},
	} {
		if got := CommandOf(step.arguments); got != step.want {
			t.Errorf("%q is told as %q, want %q", step.arguments, got, step.want)
		}
	}
}

type hubStub struct {
	mutex    sync.Mutex
	statuses []int
	keys     []string
	bodies   []map[string]any
}

func (h *hubStub) ServeHTTP(response http.ResponseWriter, request *http.Request) {
	h.mutex.Lock()
	defer h.mutex.Unlock()
	var body map[string]any
	_ = json.NewDecoder(request.Body).Decode(&body)
	h.keys, h.bodies = append(h.keys, request.Header.Get("Idempotency-Key")), append(h.bodies, body)
	response.WriteHeader(h.statuses[min(len(h.keys), len(h.statuses))-1])
}

func startStub(t *testing.T, statuses ...int) (*hubStub, *Hub, *int) {
	t.Helper()
	stub := &hubStub{statuses: statuses}
	server := httptest.NewServer(stub)
	t.Cleanup(server.Close)
	waits := 0
	hub, err := NewHub(config.Node{HubURL: server.URL}, func(error) { waits++ })
	if err != nil {
		t.Fatal(err)
	}
	return stub, hub, &waits
}

func TestAHubThatIsAwayForAMomentIsToldOnce(t *testing.T) {
	t.Parallel()
	stub, hub, waits := startStub(t, http.StatusServiceUnavailable, http.StatusAccepted)
	err := hub.Tell(t.Context(), Finished{Command: "make", Code: 2, Took: 90 * time.Second, LastLine: "password: Tr0ub4dor&3"})
	if err != nil || *waits != 1 || len(stub.keys) != 2 || stub.keys[0] == "" || stub.keys[0] != stub.keys[1] {
		t.Fatalf("%v, waited %d times, keys %q", err, *waits, stub.keys)
	}
	told := stub.bodies[1]
	if told["command"] != "make" || told["exitCode"] != 2.0 || told["tookSeconds"] != 90.0 || told["lastLine"] != nil {
		t.Errorf("the hub was told %v", told)
	}
}

func TestAnOlderHubIsNotAskedAgain(t *testing.T) {
	t.Parallel()
	stub, hub, _ := startStub(t, http.StatusNotFound)
	if err := hub.Tell(t.Context(), Finished{Command: "make"}); !errors.Is(err, ErrOldHub) || len(stub.keys) != 1 {
		t.Fatalf("%v after %d requests", err, len(stub.keys))
	}
}

func TestAHubThatStaysAwayIsGivenUp(t *testing.T) {
	t.Parallel()
	_, hub, _ := startStub(t, http.StatusServiceUnavailable)
	hub.patience = time.Millisecond
	if err := hub.Tell(t.Context(), Finished{Command: "make"}); !errors.Is(err, errAway) {
		t.Fatalf("it gives %v", err)
	}
}
