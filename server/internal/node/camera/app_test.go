package camera

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/camera/cameratest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/until"
)

type standInApp struct {
	t      *testing.T
	socket *websocket.Conn
}

func appBeside(t *testing.T) (*App, func() *standInApp) {
	t.Helper()
	app := NewApp(slog.New(slog.DiscardHandler))
	server := httptest.NewServer(http.HandlerFunc(app.ServeHTTP))
	t.Cleanup(server.Close)
	t.Cleanup(app.Close)
	return app, func() *standInApp {
		t.Helper()
		socket, _, err := websocket.Dial(t.Context(), strings.Replace(server.URL, "http", "ws", 1), nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = socket.CloseNow() })
		opened := &standInApp{t: t, socket: socket}
		opened.says(`{"cameras":[{"id":"built-in","name":"Built-in camera"}]}`)
		until.True(t, "the node knows the cameras of the app", func() bool { return len(app.List(t.Context()).Items) == 1 })
		return opened
	}
}

func (a *standInApp) says(text string) {
	a.t.Helper()
	if err := a.socket.Write(a.t.Context(), websocket.MessageText, []byte(text)); err != nil {
		a.t.Fatal(err)
	}
}

func (a *standInApp) hears() (said toApp) {
	a.t.Helper()
	ctx, cancel := context.WithTimeout(a.t.Context(), until.Patience())
	defer cancel()
	_, data, err := a.socket.Read(ctx)
	if err != nil {
		a.t.Fatal(err)
	}
	if err := json.Unmarshal(data, &said); err != nil {
		a.t.Fatal(err)
	}
	return said
}

func (a *standInApp) shows(number uint32, picture []byte) {
	a.t.Helper()
	head := binary.BigEndian.AppendUint32([]byte("MJPG"), number)
	head = binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(head, 640), 360)
	if err := a.socket.Write(a.t.Context(), websocket.MessageBinary, append(head, picture...)); err != nil {
		a.t.Fatal(err)
	}
}

func TestAnAppShowsTheMessageAndThenTheCamera(t *testing.T) {
	app, open := appBeside(t)
	desk := open()
	hub := linked(t, newCameras(app, app, quickPace, slog.New(slog.DiscardHandler)))
	phone := look(t, hub, "phone", middling)

	asked := desk.hears()
	if asked.Show == nil || !slices.Equal(asked.Show.Lookers, []looker{{Login: "ann@example.com", Device: "phone"}}) {
		t.Fatalf("the app is asked for %+v first, want the message", asked)
	}
	desk.says(string(encoded(t, map[string]any{"shown": asked.Show.Number})))
	opening := desk.hears()
	if opening.Open == nil || opening.Open.CameraID != deskCamera || opening.Open.LongestSide != 640 {
		t.Fatalf("the app is asked for %+v, want the camera", opening)
	}
	desk.says(string(encoded(t, map[string]any{"opened": opening.Open.Number})))
	phone.begins()
	picture := cameratest.JPEG(640, 360, 1)
	desk.shows(opening.Open.Number+9, []byte("of another camera"))
	desk.shows(opening.Open.Number, picture)
	if got := phone.sees(); !slices.Equal(got, picture) {
		t.Fatalf("the phone got %d bytes, want %d", len(got), len(picture))
	}

	desk.says(`{"stop":true}`)
	phone.endsWith(nodelink.CameraStopped)
	if closing := desk.hears(); closing.Close != opening.Open.Number {
		t.Fatalf("the app is asked for %+v, want that the camera closes", closing)
	}
	if last := desk.hears(); last.Show == nil || len(last.Show.Lookers) != 0 {
		t.Fatalf("the app is asked for %+v, want that the message goes", last)
	}
}

func TestAnAppThatCannotShowTheMessageGivesNoCamera(t *testing.T) {
	app, open := appBeside(t)
	desk := open()
	hub := linked(t, newCameras(app, app, quickPace, slog.New(slog.DiscardHandler)))
	phone := look(t, hub, "phone", middling)
	desk.says(string(encoded(t, map[string]any{"notShown": desk.hears().Show.Number})))
	phone.endsWith(nodelink.CameraNobodyThere)
	if next := desk.hears(); next.Open != nil {
		t.Fatal("the app is asked for the camera without a message")
	}
}

func TestACameraEndsWithItsApp(t *testing.T) {
	app, open := appBeside(t)
	hub := linked(t, newCameras(app, app, quickPace, slog.New(slog.DiscardHandler)))
	desk := open()
	phone := look(t, hub, "phone", middling)
	desk.says(string(encoded(t, map[string]any{"shown": desk.hears().Show.Number})))
	desk.says(string(encoded(t, map[string]any{"opened": desk.hears().Open.Number})))
	phone.begins()
	_ = desk.socket.CloseNow()
	phone.endsWith(nodelink.CameraAppClosed)
	until.True(t, "the node knows that the app is closed", func() bool { return app.List(t.Context()).Lacks == nodelink.CameraAppClosed })
	look(t, hub, "phone", middling).endsWith(nodelink.CameraAppClosed)
}
