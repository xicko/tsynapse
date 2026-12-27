package hub

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/nodes"
)

type idleExecutor struct{}

func (idleExecutor) Capability() nodelink.Capability                  { return nodelink.CapabilityWake }
func (idleExecutor) Available(context.Context) error                  { return nil }
func (idleExecutor) Handlers(node.Caller) map[string]nodelink.Handler { return nil }
func (idleExecutor) Run(ctx context.Context, _ node.Caller) error     { <-ctx.Done(); return nil }

func TestDocumentDescribesEveryFeature(t *testing.T) {
	document, err := Document()
	if err != nil {
		t.Fatal(err)
	}
	parsed := coretest.Decode[struct {
		Paths map[string]map[string]struct {
			OperationID string `json:"operationId"`
		} `json:"paths"`
	}](t, document)
	seen := map[string]bool{}
	for path, methods := range parsed.Paths {
		for method, operation := range methods {
			if operation.OperationID == "" || seen[operation.OperationID] {
				t.Errorf("%s %s has operation id %q", method, path, operation.OperationID)
			}
			seen[operation.OperationID] = true
		}
	}
	if len(seen) < 50 {
		t.Fatalf("found %d operations, want every feature", len(seen))
	}
}

func TestNodeLinksToTheHub(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.DiscardHandler)
	running := New(config.Hub{Environment: config.Development}, databasetest.New(t), logger)
	handler, _, err := running.Handler(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(handler)
	defer server.Close()

	settings := config.Node{HubURL: server.URL, Capabilities: []string{"wake"}}
	linked, err := node.New(t.Context(), settings, []node.Executor{idleExecutor{}}, logger)
	if err != nil {
		t.Fatal(err)
	}
	ctx, unlink := context.WithCancel(t.Context())
	finished := make(chan error, 1)
	go func() { finished <- linked.Run(ctx) }()

	waitForNode(t, handler, true)
	unlink()
	if err := until.Received(t, finished); err != nil {
		t.Fatal(err)
	}
	waitForNode(t, handler, false)
}

func waitForNode(t *testing.T, handler http.Handler, connected bool) nodes.Node {
	t.Helper()
	var found nodes.Node
	until.True(t, fmt.Sprintf("the node is connected = %v", connected), func() bool {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/nodes", nil)
		request.Host = "localhost"
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		listed := coretest.Decode[nodes.NodeList](t, recorder.Body.Bytes())
		if len(listed.Items) != 1 {
			return false
		}
		found = listed.Items[0]
		return found.Connected == connected
	})
	return found
}
