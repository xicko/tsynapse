//go:build darwin || linux

package tmux

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestASequenceThatIsCutGoesOnAfterTheScreenWasDrawn(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	for name, check := range map[string]struct{ first, rest, shown string }{
		"a colour":        {`\033[3`, `1mred`, "\x1b[31mred"},
		"only its escape": {`\033`, `[31mred`, "\x1b[31mred"},
		"a title":         {`\033]2;a ti`, `tle\007red`, "\x1b]2;a title\ared"},
		"a question":      {`\033[6`, `nred`, "red"},
	} {
		goesOn := filepath.Join(t.TempDir(), "goes on")
		opened, wanted := keeper.script(t, fmt.Sprintf(
			`printf 'before%s'; until [ -e '%s' ]; do sleep 0.01; done; printf '%s after'; sleep 600`, check.first, goesOn, check.rest))
		read(t, opened).waitFor("before")
		again, drawn, err := keeper.TakeUp(t.Context(), wanted.Name)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(again.Close)
		if err := os.WriteFile(goesOn, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		output := read(t, again)
		output.shown.Write(drawn)
		output.waitFor("after")
		_, last, _ := strings.Cut(output.shown.String(), usualLetters)
		if want := "\x1b[1;7H" + check.shown + " after"; last != want {
			t.Errorf("%s: after the screen came %q, want %q", name, last, want)
		}
	}
}
