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
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/node/camera/cameratest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/printed/printedtest"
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
		opened := &standInApp{t: t, socket: dialed(t, server.URL)}
		opened.proves(app.Key(), server.Listener.Addr().String())
		opened.says(`{"cameras":[{"id":"built-in","name":"Built-in camera"}]}`)
		until.True(t, "the node knows the cameras of the app", func() bool { return len(app.List(t.Context()).Items) == 1 })
		return opened
	}
}

func dialed(t *testing.T, address string) *websocket.Conn {
	t.Helper()
	socket, _, err := websocket.Dial(t.Context(), strings.Replace(address, "http", "ws", 1), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = socket.CloseNow() })
	return socket
}

func (a *standInApp) proves(key, address string) {
	a.t.Helper()
	challenge := strings.Repeat("0f", challengeLength)
	a.says(`{"challenge":"` + challenge + `"}`)
	_, data, err := a.socket.Read(a.t.Context())
	if err != nil {
		a.t.Fatal(err)
	}
	var node proving
	if err := json.Unmarshal(data, &node); err != nil || len(node.Challenge) != 2*challengeLength || node.Proof != proofOf(key, byNode, address, challenge, node.Challenge) {
		a.t.Fatalf("the node does not prove itself: %s, %v", data, err)
	}
	a.says(`{"proof":"` + proofOf(key, byApp, address, challenge, node.Challenge) + `"}`)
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

func TestANewAppWithoutAListTakesThePlaceOfTheOneBefore(t *testing.T) {
	app, open := appBeside(t)
	_ = open()
	until.Received(t, app.Changed())
	if !app.IsThere() {
		t.Fatal("the app gave its cameras and is not there")
	}
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	next := &standInApp{t: t, socket: dialed(t, server.URL)}
	next.proves(app.Key(), server.Listener.Addr().String())
	until.Received(t, app.Changed())
	if app.IsThere() {
		t.Fatal("the cameras of the app before still count")
	}
	next.says(`{"cameras":[]}`)
	until.True(t, "the next app gives its list", app.IsThere)
}

func TestTheProofsAreWhatTheContractNames(t *testing.T) {
	ofApp, ofNode := strings.Repeat("a", 64), strings.Repeat("b", 64)
	for who, want := range map[string]string{
		byNode: "57199e5fbcc7312efbb7bd55286a4f8efadc2f5ff0a150d4ef9cb28c24e0e7eb",
		byApp:  "2ab8438bba5d4114fcaccb8707da184f37a22e115ee875a908deeb5580b595fb",
	} {
		if got := proofOf("key", who, "127.0.0.1:49213", ofApp, ofNode); got != want {
			t.Errorf("the proof of the %s is %s, want %s", who, got, want)
		}
	}
}

func TestAProgramThatDoesNotProveItselfGivesNoCameras(t *testing.T) {
	app, _ := appBeside(t)
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	address, challenge := server.Listener.Addr().String(), strings.Repeat("0f", challengeLength)
	for name, answer := range map[string]func(ofNode proving) string{
		"no challenge":             nil,
		"another key":              func(node proving) string { return proofOf("nope", byApp, address, challenge, node.Challenge) },
		"the proof of the node":    func(node proving) string { return node.Proof },
		"another address":          func(node proving) string { return proofOf(app.Key(), byApp, "127.0.0.1:1", challenge, node.Challenge) },
		"another challenge before": func(proving) string { return proofOf(app.Key(), byApp, address, challenge, challenge) },
	} {
		t.Run(name, func(t *testing.T) {
			program := &standInApp{t: t, socket: dialed(t, server.URL)}
			if answer == nil {
				program.says(`{"cameras":[{"id":"built-in","name":"Built-in camera"}]}`)
			} else {
				program.says(`{"challenge":"` + challenge + `"}`)
				_, data, err := program.socket.Read(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				var node proving
				if err := json.Unmarshal(data, &node); err != nil {
					t.Fatal(err)
				}
				program.says(`{"proof":"` + answer(node) + `"}`)
			}
			if _, _, err := program.socket.Read(t.Context()); websocket.CloseStatus(err) != statusUnproven {
				t.Fatalf("the program hears %v, want the end %d", err, statusUnproven)
			}
			if app.current() != nil {
				t.Fatal("the node takes the cameras of this program")
			}
		})
	}
}

func TestASilentProgramIsRefusedInTimeAndALoudOneAtOnce(t *testing.T) {
	refused := func(proving time.Duration, says string) error {
		t.Helper()
		app := NewApp(slog.New(slog.DiscardHandler))
		app.proving = proving
		server := httptest.NewServer(app)
		t.Cleanup(server.Close)
		program := &standInApp{t: t, socket: dialed(t, server.URL)}
		if says != "" {
			program.says(says)
		}
		ctx, cancel := context.WithTimeout(t.Context(), until.Patience())
		defer cancel()
		_, _, err := program.socket.Read(ctx)
		if err == nil || ctx.Err() != nil || app.current() != nil {
			t.Fatalf("the node does not refuse the program: %v", err)
		}
		return err
	}
	if err := refused(50*time.Millisecond, ""); websocket.CloseStatus(err) != statusUnproven {
		t.Errorf("a silent program hears %v, want the end %d", err, statusUnproven)
	}
	_ = refused(time.Hour, `{"challenge":"`+strings.Repeat("0f", longestProof)+`"}`)
}

func TestFailedProofsDoNotFillTheLog(t *testing.T) {
	var log printedtest.Buffer
	app := NewApp(slog.New(slog.NewTextHandler(&log, nil)))
	server := httptest.NewServer(app)
	t.Cleanup(server.Close)
	for range 3 {
		program := &standInApp{t: t, socket: dialed(t, server.URL)}
		program.says(`{}`)
		if _, _, err := program.socket.Read(t.Context()); websocket.CloseStatus(err) != statusUnproven {
			t.Fatalf("the program hears %v, want the end %d", err, statusUnproven)
		}
	}
	if lines := log.Count("did not prove"); lines != 1 {
		t.Fatalf("the log has %d lines, want 1", lines)
	}
}
