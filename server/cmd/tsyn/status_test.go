package main

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/hub"
)

func TestTheStatusOfARunningHub(t *testing.T) {
	t.Parallel()
	settings := hubSettings(t, databasetest.New(t).Config().ConnString(), t.TempDir())
	if _, err := hub.ReadStatus(t.Context(), settings); err == nil {
		t.Error("a hub that does not run gave a status")
	}
	startHub(t, settings)
	text, err := hub.ReadStatus(t.Context(), settings)
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"tsynapse hub ", "running since ", "disk: ", "database: ", "computers:", "devices, "} {
		if !strings.Contains(text, part) {
			t.Errorf("%q is missing in\n%s", part, text)
		}
	}
}
