//go:build darwin || linux

package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/push"
)

func TestTellSaysThatACommandHasEnded(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, t.TempDir())
	}
	var output bytes.Buffer
	tell := func(arguments ...string) error {
		output.Reset()
		return run(t.Context(), append([]string{"tell"}, arguments...), strings.NewReader(""), &output)
	}
	if err := tell("sh", "-c", "echo ran"); err == nil || output.Len() > 0 {
		t.Fatalf("without a hub the command ran: %q, %v", output.String(), err)
	}
	hub, _ := startHub(t, hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir()))
	t.Setenv("TSYN_HUB_URL", hub)
	if err := tell("sh", "-c", "echo first; echo all is well"); err != nil || output.String() != "first\nall is well\n" {
		t.Fatalf("a command that goes well gives %q, %v", output.String(), err)
	}
	err := tell("--quiet", "sh", "-c", "echo private; exit 7")
	if code, isSaid := exitCode(err); code != 7 || !isSaid || output.String() != "private\n" {
		t.Fatalf("a command that fails gives %q, %v", output.String(), err)
	}
	if err := tell("no-such-program"); err == nil {
		t.Fatal("a command that does not exist went well")
	}
	var told struct{ Items []push.Announcement }
	if err := json.Unmarshal(call(t, "GET", hub+"/api/v1/announcements", "", nil), &told); err != nil {
		t.Fatal(err)
	}
	if len(told.Items) != 2 {
		t.Fatalf("the hub told %+v", told.Items)
	}
	failed, done := told.Items[0], told.Items[1]
	if !strings.HasSuffix(done.Title, " is done") || !strings.HasSuffix(done.Body, "\nall is well") {
		t.Errorf("a command that went well is told as %+v", done)
	}
	if !strings.HasSuffix(failed.Title, " failed") || !strings.HasSuffix(failed.Body, "exit code 7") {
		t.Errorf("a command that failed is told as %+v", failed)
	}
}
