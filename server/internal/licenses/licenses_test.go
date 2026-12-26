package licenses_test

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/licenses"
)

func TestTheProgramsForPhonesStandInTheListLikeALibrary(t *testing.T) {
	t.Parallel()
	parts := strings.Split(licenses.Text(), "\n"+strings.Repeat("-", 72)+"\n")
	if len(parts) < 3 {
		t.Fatalf("there are only %d parts", len(parts))
	}
	for index, want := range []string{"scrcpy", "agent-device"} {
		heading, text, _ := strings.Cut(parts[len(parts)-2+index], "\n\n")
		if !strings.Contains(heading, want) || !strings.Contains(heading, " https://") || strings.Contains(heading, "\n") {
			t.Errorf("%q does not name %s in one line", heading, want)
		}
		if len(text) < 500 {
			t.Errorf("%s has no license", want)
		}
	}
}
