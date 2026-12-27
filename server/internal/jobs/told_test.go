package jobs

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/wording"
)

func TestWhatACommandPrintedIsNotTranslated(t *testing.T) {
	t.Parallel()
	ended := int64(1)
	for name, test := range map[string]struct {
		run  JobRun
		want string
	}{
		"printed":       {JobRun{ExitCode: &ended, Message: "make was not found"}, "make was not found"},
		"took too long": {JobRun{ExitCode: &ended, Message: "it was stopped after 10 minutes"}, "10 минут ажиллаад зогсоогдсон"},
		"did not run":   {JobRun{Message: "Kettle is not connected"}, "Kettle холбогдоогүй байна"},
	} {
		if got, _ := test.run.ToldIn(wording.Mongolian).(JobRun); got.Message != test.want {
			t.Errorf("%s: %q, want %q", name, got.Message, test.want)
		}
	}
}
