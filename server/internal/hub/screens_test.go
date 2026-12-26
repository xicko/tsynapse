//go:build darwin || linux

package hub

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/node/adb"
	"github.com/xicko/tsynapse/server/internal/node/adb/adbtest"
	"github.com/xicko/tsynapse/server/internal/node/screen"
	"github.com/xicko/tsynapse/server/internal/node/screen/screentest"
	"github.com/xicko/tsynapse/server/internal/screens"
)

func TestTheScreenOfAPhoneIsShownAsLongAsADBMayBeUsed(t *testing.T) {
	t.Parallel()
	home := identity.Caller{Login: "me@example.com", DeviceID: "nHOME1CNTRL", DeviceName: "home.example.ts.net"}
	owner := identity.Caller{Login: "me@example.com", DeviceID: "phone", DeviceName: "phone.example.ts.net"}
	phone, display := adbtest.New(t), screentest.New(t)
	phone.List("100.64.0.7:5555 device")
	logger := slog.New(slog.DiscardHandler)
	executor := adb.New(config.Node{ADBPath: phone.Path}, logger)
	t.Cleanup(executor.Close)
	executor.ShowLiveIn(screen.New("", func(context.Context) (string, error) { return display.Program, nil }, executor.HoldCable, logger))
	joined := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{owner.Login}})
	joined.link(t, home, executor)

	const wanted = `{"deviceId":"phone","quality":{"longestSide":1280,"bitRate":4000000,"framesPerSecond":60}}`
	coretest.WantStatus(t, joined.post(t, owner, "/screens", wanted), http.StatusServiceUnavailable)
	trust := "/nodes/" + home.DeviceID + "/trust/adb"
	coretest.WantStatus(t, joined.send(t, owner, http.MethodPut, trust, ""), http.StatusNoContent)
	answer := httptest.NewRecorder()
	joined.handlerFor(owner).ServeHTTP(answer, requestTo(t, http.MethodPost, "/screens", wanted))
	coretest.WantStatus(t, answer.Code, http.StatusCreated)
	opened := coretest.Decode[screens.Screen](t, answer.Body.Bytes())

	server := httptest.NewServer(joined.handlerFor(owner))
	t.Cleanup(server.Close)
	address := strings.Replace(server.URL, "http", "ws", 1) + "/api/v1/screens/" + opened.ID + "/stream"
	viewer, _, err := websocket.Dial(t.Context(), address, nil)
	if err != nil {
		t.Fatal(err)
	}
	viewer.SetReadLimit(4 << 20)
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	defer cancel()
	shown := display.Next()
	for _, packet := range [][]byte{shown.Resize(576, 1280), shown.Config(), shown.Key(100_000)} {
		if _, got, err := viewer.Read(ctx); err != nil || !bytes.Equal(got, packet) {
			t.Fatalf("received %d bytes, %v, want the packet of %d bytes", len(got), err, len(packet))
		}
	}
	back := []byte{4, 0}
	if err := viewer.Write(ctx, websocket.MessageBinary, back); err != nil {
		t.Fatal(err)
	}
	if told := shown.Told(); !bytes.Equal(told, back) {
		t.Fatalf("the phone was told %v, want %v", told, back)
	}

	coretest.WantStatus(t, joined.send(t, owner, http.MethodDelete, trust, ""), http.StatusNoContent)
	shown.LastWord()
	for err == nil {
		_, _, err = viewer.Read(ctx)
	}
	if status := websocket.CloseStatus(err); status != 4004 {
		t.Fatalf("the socket ended with %v, want that the screen is gone", err)
	}
}
