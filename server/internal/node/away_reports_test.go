package node

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

func TestTheNodeAsksWhetherTheHubIsThere(t *testing.T) {
	t.Parallel()
	var status atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/readyz" {
			t.Errorf("asked for %s", request.URL.Path)
		}
		response.WriteHeader(int(status.Load()))
	}))
	defer server.Close()
	node := newNode(t, config.Node{HubURL: server.URL}, &bytes.Buffer{})
	for answer, isThere := range map[int32]bool{
		http.StatusNoContent: true, http.StatusForbidden: true, http.StatusInternalServerError: true,
		http.StatusBadGateway: false, http.StatusServiceUnavailable: false, http.StatusGatewayTimeout: false,
	} {
		status.Store(answer)
		if err := node.askHub(t.Context()); (err == nil) != isThere {
			t.Errorf("after %d askHub() = %v", answer, err)
		}
	}
	server.Close()
	if err := node.askHub(t.Context()); err == nil {
		t.Error("a hub that does not run counts as there")
	}
}

func TestTheNodeTakesTheOrdersForTheLookout(t *testing.T) {
	t.Parallel()
	answers := make(chan error, 3)
	greets := map[string]nodelink.Handler{
		nodelink.MethodHello: func(context.Context, json.RawMessage, *nodelink.Stream) (any, error) {
			return nodelink.Welcome{}, nil
		},
	}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		connection, err := websocket.Accept(response, request, nil)
		if err != nil {
			return
		}
		peer := nodelink.NewPeer(connection, "h", greets, slog.New(slog.DiscardHandler))
		go func() {
			answers <- peer.Call(request.Context(), nodelink.MethodLookout, nodelink.Lookout{}, nil)
			answers <- peer.Call(request.Context(), nodelink.MethodHubLeaves, struct{}{}, nil)
			answers <- peer.Call(request.Context(), nodelink.MethodLookout, nodelink.Lookout{Project: "../elsewhere", Access: "access"}, nil)
			_ = connection.CloseNow()
		}()
		_ = peer.Run(request.Context())
	}))
	defer server.Close()
	_ = newNode(t, config.Node{HubURL: server.URL}, &bytes.Buffer{}).connect(t.Context())
	for _, wantsInvalid := range []bool{false, false, true} {
		if err := until.Received(t, answers); nodelink.HasCode(err, nodelink.CodeInvalid) != wantsInvalid || err != nil != wantsInvalid {
			t.Errorf("the node answers %v", err)
		}
	}
}
