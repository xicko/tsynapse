//go:build darwin || linux

package tmux

import (
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/until"
)

func TestOnlyWhatIsMissingIsShownAtTheEnd(t *testing.T) {
	t.Parallel()
	bold, long := "me@desk ~ % \x1b[1mexit\x1b[0m", strings.Repeat("of the output ", 6)
	screen := func(cursor string, lines ...string) paneScreen {
		drawn := paneScreen{state: record{"cursor_x": cursor, "pane_height": "9", "scroll_region_lower": "8"}, history: [][]byte{[]byte(lines[0])}}
		for _, line := range lines {
			drawn.shown = append(drawn.shown, []byte(line))
		}
		return drawn
	}
	for name, check := range map[string]struct {
		screen            paneScreen
		received, missing string
	}{
		"nothing":                      {screen("0", "ready", bold, "", ""), "ready\r\nme@desk ~ % exit\r\n", ""},
		"nothing of an edited line":    {screen("0", "ready", bold), "\x1b]2;a title\a\x1b[32mme\x1b[0m@desk ~ % e\bex\x1b[90mpect\x1b[4D\x1b[Kit\r\n", ""},
		"nothing after a blank":        {screen("0", bold), "me@desk ~ % exix\b \bt\r\n", ""},
		"nothing of nothing":           {screen("0", "", ""), "", ""},
		"everything":                   {screen("0", "last words", ""), "", "last words\r\n"},
		"the next lines":               {screen("0", long+"1", long+"2", "", "end"), long + "1\r\n", long + "2\r\n\r\nend\r\n"},
		"the lines after a blank":      {screen("3", long+"1", "", "end"), long + "1\r\n\r\n", "end"},
		"the end of the line":          {screen("0", long+"1", long+"2"), long + "1\r\n" + long[:20], eraseLine + long + "2\r\n"},
		"a last line that came before": {screen("3", "$", long+"1", "$", long+"2", "$"), "$\r\n" + long + "1\r\n", "$\r\n" + long + "2\r\n$"},
		"a line that was not ended":    {screen("3", long+"1", "end"), long + "1", "\r\nend"},
	} {
		if missing := string(check.screen.after([]byte(check.received))); missing != check.missing {
			t.Errorf("%s: %q, want %q", name, missing, check.missing)
		}
	}
	if drawn := string(screen("0", "one", "two").after([]byte("something else entirely\r\n"))); !strings.HasPrefix(drawn, startOver) || !strings.Contains(drawn, "one\r\ntwo") {
		t.Errorf("a screen that is not recognized is shown as %q", drawn)
	}
}

func (k *Keeper) everythingFrom(t *testing.T, path string, arguments []string, typed string) string {
	t.Helper()
	opened, err := k.Start(t.Context(), Shell{
		Name: uuid.NewString(), Path: path, Arguments: arguments, Directory: "/", Columns: 80, Rows: 24,
		Environment: []string{"PATH=" + os.Getenv("PATH"), "TERM=xterm-256color", "LANG=en_US.UTF-8", "HOME=/var/empty"},
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(opened.Close)
	output := read(t, opened)
	for _, key := range typed {
		opened.Type([]byte(string(key)))
		<-time.After(5 * time.Millisecond)
	}
	overdue := time.After(until.Patience())
	for {
		select {
		case news, goesOn := <-output.news:
			if !goesOn {
				return output.shown.String()
			}
			output.shown.Write(news)
		case <-overdue:
			t.Fatalf("it never ended: %q", output.shown.String())
		}
	}
}

func TestTheLastWordsOfAShellArrive(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	for range 40 {
		shown := keeper.everythingFrom(t, "/bin/sh", []string{"-sh", "-c", "echo last words"}, "")
		if !strings.Contains(shown, "last words") {
			t.Fatalf("only %q arrived", shown)
		}
		if strings.Contains(shown, startOver) || strings.Count(shown, "last words") != 1 {
			t.Fatalf("it arrived as %q", shown)
		}
	}
}

func TestAShellThatIsLeftIsNotDrawnAgain(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	for path, arguments := range map[string][]string{"/bin/zsh": {"-zsh", "-f"}, "/bin/bash": {"-bash", "--norc", "--noprofile"}} {
		if _, err := os.Stat(path); err != nil {
			t.Logf("NOT TESTED: %s is not here", path)
			continue
		}
		shown := keeper.everythingFrom(t, path, arguments, "echo one two\rexix\bt\r")
		if !strings.Contains(shown, "one two") || strings.Contains(shown, startOver) {
			t.Errorf("%s showed %q", path, shown)
		}
	}
}

func TestTheProcessOfAnEndedShellIsKnownWithoutTmuxNamingIt(t *testing.T) {
	t.Parallel()
	keeper := newKeeper(t, time.Hour)
	opened, wanted := keeper.script(t, "exit 3")
	if code := opened.Wait(); code != 3 {
		t.Fatalf("exit code = %d, want 3", code)
	}
	marks := newMarks()
	printed, err := keeper.server.run(t.Context(), "list-panes", "-t", exactly(wanted.Name), "-F", marks.format("held", heldFields))
	if err != nil {
		t.Fatal(err)
	}
	pane := marks.records(printed, "held", heldFields)[0]
	pane["pane_pid"] = ""
	if leader := pane.leader(); leader != opened.Leader() || leader <= 1 {
		t.Fatalf("the shell was process %d, want %d", leader, opened.Leader())
	}
	before := record{"pane_pid": "42", leaderNote: ""}
	if leader := before.leader(); leader != 42 {
		t.Fatalf("a shell from before the note was process %d, want 42", leader)
	}
}
