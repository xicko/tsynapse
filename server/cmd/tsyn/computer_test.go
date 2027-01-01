package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/camera"
	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestTheAppAsksWhatWouldEnd(t *testing.T) {
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"wake"}, StateDir: t.TempDir()}
	for name, isRunning := range map[string]bool{"before it runs": false, "while it runs": true} {
		t.Run(name, func(t *testing.T) {
			var written bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&written, nil))
			here := &computer{settings: settings, output: io.Discard, logger: logger, app: camera.NewApp(logger)}
			if isRunning {
				if _, err := here.start(context.Background()); err != nil {
					t.Fatal(err)
				}
			}
			here.follow(strings.NewReader(`{"ends":true}` + "\n"))
			if log := written.String(); !strings.Contains(log, messageEnds) || !strings.Contains(log, `"work":[]`) || strings.Contains(log, messageRests) {
				t.Fatalf("the log has %s", log)
			}
			if len(here.settings.Capabilities) != 1 {
				t.Fatalf("the question changed the settings to %+v", here.settings)
			}
		})
	}
}

func TestALongListOfWorkIsCut(t *testing.T) {
	work := make([]node.Work, mostNamed)
	for index := range work {
		work[index].What = "an agent at work in app"
	}
	if names := namesOf(work, wording.English); len(names) != mostNamed || names[0] != "an agent at work in app" {
		t.Fatalf("got %q", names)
	}
	names := namesOf(append(work, make([]node.Work, 3)...), wording.English)
	if len(names) != mostNamed+1 || names[mostNamed] != "3 more" {
		t.Fatalf("got %q", names)
	}
}

func TestTheAppAsksWhetherItsNodeCanRest(t *testing.T) {
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"wake"}, StateDir: t.TempDir()}
	for name, isRunning := range map[string]bool{"before it runs": false, "while it runs": true} {
		t.Run(name, func(t *testing.T) {
			var written bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&written, nil))
			here := &computer{settings: settings, output: io.Discard, logger: logger, app: camera.NewApp(logger)}
			if isRunning {
				if _, err := here.start(context.Background()); err != nil {
					t.Fatal(err)
				}
			}
			here.follow(strings.NewReader(`{"rest":false,"capabilities":["wake"],"stayAwake":true}` + "\n"))
			if strings.Contains(written.String(), messageRests) {
				t.Fatalf("a change of the settings made it rest: %s", written.String())
			}
			here.follow(strings.NewReader(`{"couldRest":true}` + "\n"))
			if log := written.String(); !strings.Contains(log, messageCould) || !strings.Contains(log, `"reason":""`) || strings.Contains(log, messageRests) {
				t.Fatalf("the log has %s", log)
			}
			here.follow(strings.NewReader(`{"rest":true}` + "\n"))
			if !strings.Contains(written.String(), messageRests) {
				t.Fatalf("the log has %s", written.String())
			}
			if len(here.settings.Capabilities) != 1 || !here.settings.StayAwake {
				t.Fatalf("the question changed the settings to %+v", here.settings)
			}
		})
	}
}

func TestRunningWorkIsNamedInTheLanguageOfTheApp(t *testing.T) {
	work := []node.Work{{What: "an agent at work in app"}, {What: "a file arrives. It continues afterwards"}, {What: "something else"}}
	want := []string{"app дотор ажиллаж байгаа агент", "файл ирж байна. Дараа нь үргэлжилнэ", "something else"}
	if names := namesOf(work, wording.Mongolian); !slices.Equal(names, want) {
		t.Fatalf("got %q, want %q", names, want)
	}
}
