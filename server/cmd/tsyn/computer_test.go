package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
)

func TestTheAppAsksWhatWouldEnd(t *testing.T) {
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"wake"}, StateDir: t.TempDir()}
	for name, isRunning := range map[string]bool{"before it runs": false, "while it runs": true} {
		t.Run(name, func(t *testing.T) {
			var written bytes.Buffer
			here := &computer{settings: settings, output: io.Discard, logger: slog.New(slog.NewJSONHandler(&written, nil))}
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
	if names := namesOf(work); len(names) != mostNamed || names[0] != "an agent at work in app" {
		t.Fatalf("got %q", names)
	}
	names := namesOf(append(work, make([]node.Work, 3)...))
	if len(names) != mostNamed+1 || names[mostNamed] != "3 more" {
		t.Fatalf("got %q", names)
	}
}

func TestTheAppAsksWhetherItsNodeCanRest(t *testing.T) {
	settings := config.Node{HubURL: "http://127.0.0.1:1", Capabilities: []string{"wake"}, StateDir: t.TempDir()}
	for name, isRunning := range map[string]bool{"before it runs": false, "while it runs": true} {
		t.Run(name, func(t *testing.T) {
			var written bytes.Buffer
			here := &computer{settings: settings, output: io.Discard, logger: slog.New(slog.NewJSONHandler(&written, nil))}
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
