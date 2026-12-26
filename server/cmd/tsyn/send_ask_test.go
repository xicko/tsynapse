package main

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/apart"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/node/running"
	"github.com/xicko/tsynapse/server/internal/node/send"
)

func TestTheDeviceForAFileIsAskedAndSuggestedTheNextTime(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	home := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, home)
	}
	if err := os.MkdirAll(configFolder(), 0o700); err != nil {
		t.Fatal(err)
	}
	takers := []send.Recipient{{ID: "n1", Name: "Desk", Connected: true}, {ID: "n2", Name: "phone"}}
	for _, step := range []struct {
		typed string
		want  string
		says  string
	}{
		{"\n", "n1", "Number or name [1]"},
		{"2\r\n", "n2", "2  phone  (gets it when it is on)"},
		{"\n", "n2", "Number or name [2]"},
		{"9\nnobody\nDESK\n", "n1", "There is no such device in the list."},
		{"3\n", "", "3  every device"},
		{"\n", "", "Number or name [3]"},
		{"1", "n1", "Send report.pdf to"},
	} {
		var shown bytes.Buffer
		found, err := chooseRecipient("report.pdf", takers, bufio.NewReader(strings.NewReader(step.typed)), &shown)
		if err != nil || found.ID != step.want || !strings.Contains(shown.String(), step.says) {
			t.Fatalf("%q means %+v, %v after\n%s", step.typed, found, err, shown.String())
		}
	}
	if _, err := chooseRecipient("report.pdf", takers, bufio.NewReader(strings.NewReader("")), &bytes.Buffer{}); !errors.Is(err, errNoChoice) {
		t.Fatalf("a closed window sends: %v", err)
	}
}

func TestAnAskedFileIsSentAndAFailureCanBeRead(t *testing.T) {
	if apart.Ran(t) {
		return
	}
	hub, _ := startHub(t, hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir()))
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "AppData"} {
		t.Setenv(name, t.TempDir())
	}
	t.Setenv("TSYN_HUB_URL", hub)
	report := filepath.Join(t.TempDir(), "a & b.txt")
	if err := os.WriteFile(report, []byte("a line"), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, err := sendWith(t, "\n", "--ask", report); err != nil || !strings.HasSuffix(got, "a & b.txt is on the hub for every device") {
		t.Fatalf("it says %q, %v", got, err)
	}
	got, err := sendWith(t, "1\n\n", "--ask", report+".gone")
	var ended running.Ended
	if !errors.As(err, &ended) || !strings.Contains(got, "a & b.txt.gone") || !strings.HasSuffix(got, "Press Enter to close this window") {
		t.Fatalf("it says %q, %v", got, err)
	}
	if _, err := sendWith(t, "", "--ask", "--to", "desk", report); err == nil || !strings.Contains(err.Error(), "neither with --to") {
		t.Fatalf("two ways to choose a device give %v", err)
	}
}
