package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/files"
)

func sendWith(t *testing.T, input string, arguments ...string) (string, error) {
	t.Helper()
	var output bytes.Buffer
	err := run(t.Context(), append([]string{"send"}, arguments...), strings.NewReader(input), &output)
	return strings.TrimSpace(output.String()), err
}

func TestSendPutsFilesOnTheHub(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	hub, _ := startHub(t, hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir()))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("AppData", t.TempDir())
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(report, []byte(strings.Repeat("a line\n", 1000)), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := sendWith(t, "", report); err == nil || !strings.Contains(err.Error(), "Name it with --hub") {
		t.Fatalf("without a hub it gives %v", err)
	}
	t.Setenv("TSYN_HUB_URL", hub)
	for _, step := range []struct {
		input     string
		arguments []string
		want      string
	}{
		{"", []string{report, "--keep", "7d"}, "report.txt is on the hub for every device"},
		{"", []string{"--keep", "7d", report}, "report.txt was sent before and did not change. --again sends it once more"},
		{"", []string{"--again", report, "--keep=7d"}, "report.txt is on the hub for every device"},
		{"a dump", []string{"-", "--name", "notes.sql"}, "notes.sql is on the hub for every device"},
	} {
		if got, err := sendWith(t, step.input, step.arguments...); err != nil || got != step.want {
			t.Fatalf("send %v gives %q, %v", step.arguments, got, err)
		}
	}
	folder := filepath.Join(t.TempDir(), "Holiday")
	for _, name := range []string{"map.txt", "day 1/a.txt", "day 1/b.txt"} {
		place := filepath.Join(folder, name)
		if err := os.MkdirAll(filepath.Dir(place), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(place, []byte(name), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{"Holiday (3 files) is on the hub for every device", "Holiday (3 files) was sent before and did not change. --again sends it once more"} {
		if got, err := sendWith(t, "", folder); err != nil || got != want {
			t.Fatalf("a folder gives %q, %v", got, err)
		}
	}
	var entries struct{ Items []files.FileEntry }
	if err := json.Unmarshal(call(t, "GET", hub+"/api/v1/file-entries", "", nil), &entries); err != nil {
		t.Fatal(err)
	}
	if len(entries.Items) != 4 || entries.Items[0].Group == nil || entries.Items[0].Group.Arrived != 3 {
		t.Fatalf("the hub lists %+v", entries.Items)
	}
	call(t, "DELETE", hub+"/api/v1/file-groups/"+entries.Items[0].Group.ID, "", nil)
	if _, err := sendWith(t, "", report, "--to", "nowhere"); err == nil || !strings.Contains(err.Error(), `there is no device "nowhere"`) {
		t.Fatalf("an unknown device gives %v", err)
	}

	var stored struct{ Items []files.File }
	if err := json.Unmarshal(call(t, "GET", hub+"/api/v1/files", "", nil), &stored); err != nil {
		t.Fatal(err)
	}
	if len(stored.Items) != 3 || stored.Items[0].Name != "notes.sql" || stored.Items[0].ExpiresAt != nil || stored.Items[1].ExpiresAt == nil {
		t.Fatalf("the hub has %+v", stored.Items)
	}
	if content := call(t, "GET", hub+"/api/v1/files/"+stored.Items[0].ID+"/content", "", nil); string(content) != "a dump" {
		t.Fatalf("the input arrived as %q", content)
	}
}

func TestSendExplainsWhatIsWrong(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://127.0.0.1:1")
	for reason, arguments := range map[string][]string{
		"name a file to send":            {},
		"--name is for one file":         {"--name", "a", "b", "c"},
		"the standard input has no name": {"-"},
		"write it like 12h or 7d":        {"--keep", "soon", "a"},
		"flag provided but not defined":  {"a", "--unknown"},
		"invalid value \"later\"":        {"--patience", "later", "a"},
		"gave up after waiting for 0s":   {"--patience", "0s", "--to", "desk", "a"},
	} {
		if _, err := sendWith(t, "", arguments...); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("send %v gives %v, want %q", arguments, err, reason)
		}
	}
}

func TestAnInterruptedSendSaysHowItGoesOn(t *testing.T) {
	t.Setenv("TSYN_HUB_URL", "http://127.0.0.1:1")
	report := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(report, []byte("a line"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, interrupt := context.WithCancel(t.Context())
	interrupt()
	if err := run(ctx, []string{"send", report}, strings.NewReader(""), io.Discard); !errors.Is(err, errInterrupted) {
		t.Fatalf("it gives %v", err)
	}
}

func TestAKeepTimeIsReadInDaysToo(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{"7d": "168h0m0s", "90m": "1h30m0s", "3650d": "87600h0m0s"} {
		if kept, err := readKeep(text); err != nil || kept.String() != want {
			t.Errorf("%s is %s, %v", text, kept, err)
		}
	}
	for _, text := range []string{"", "d", "-1d", "0d", "10ms", "3651d", "99999999999d", "1w"} {
		if kept, err := readKeep(text); err == nil {
			t.Errorf("%q is %s", text, kept)
		}
	}
}
