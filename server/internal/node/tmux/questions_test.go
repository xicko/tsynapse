package tmux

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestOnlyQuestionsThatTmuxAnswersAreTakenOut(t *testing.T) {
	t.Parallel()
	oldest, colours, themes, newest := version{3, 3}, version{3, 4}, version{3, 6}, version{4, 0}
	for name, testCase := range map[string]struct {
		output string
		asked  []version
	}{
		"device attributes":           {"\x1b[c", []version{oldest, newest}},
		"device attributes with zero": {"\x1b[0c", []version{oldest, newest}},
		"secondary attributes":        {"\x1b[>c", []version{oldest, newest}},
		"name of the terminal":        {"\x1b[>q", []version{oldest, newest}},
		"status":                      {"\x1b[5n", []version{oldest, newest}},
		"cursor position":             {"\x1b[6n", []version{oldest, newest}},
		"size":                        {"\x1b[18t", []version{oldest, newest}},
		"text colour":                 {"\x1b]10;?\x1b\\", []version{colours, newest}},
		"background":                  {"\x1b]11;?\a", []version{colours, newest}},
		"light or dark":               {"\x1b[?996n", []version{themes, newest}},
		"pasting mode":                {"\x1b[?2004$p", []version{themes, newest}},
		"cursor style":                {"\x1bP$q q\x1b\\", []version{themes, newest}},
		"whole frames":                {"\x1b[?2026$p", []version{{3, 7}, newest}},
		"keyboard protocol":           {"\x1b[?u", nil},
		"a colour of the palette":     {"\x1b]4;1;?\a", nil},
		"a new background":            {"\x1b]11;#ffffff\a", nil},
		"a title":                     {"\x1b]0;10;?\a", nil},
		"a cursor style":              {"\x1b[5 q", nil},
		"a colour":                    {"\x1b[38;5;6m", nil},
		"a picture":                   {"\x1bPq#0;2;0;0;0\x1b\\", nil},
		"letters":                     {"\x1b(B\x1b=", nil},
		"a broken sequence":           {"\x1b[6\r\nn\x1b]11;\x1b[1m", nil},
		"an escape after another":     {"\x1b\x1b[1m", nil},
	} {
		for _, running := range []version{oldest, colours, themes, {3, 7}, newest} {
			isAnswered := len(testCase.asked) > 0 && running.isAtLeast(testCase.asked[0].major, testCase.asked[0].minor)
			want := "before" + testCase.output + "after é"
			if isAnswered {
				want = "beforeafter é"
			}
			whole := []byte("before" + testCase.output + "after é")
			for cut := range len(whole) {
				filter := questions{answeredBy: running, changed: func(string, bool) {}}
				got := string(filter.without(slices.Clone(whole[:cut]))) + string(filter.without(slices.Clone(whole[cut:]))) + string(filter.rest())
				if got != want {
					t.Fatalf("%s in tmux %d.%d, cut at %d: %q, want %q", name, running.major, running.minor, cut, got, want)
				}
			}
		}
	}
}

func TestAnUnfinishedSequenceWaitsOnlyForItsEnd(t *testing.T) {
	t.Parallel()
	filter := questions{changed: func(string, bool) {}}
	if got := string(filter.without([]byte("text\x1b[6"))); got != "text" {
		t.Fatalf("%q arrives", got)
	}
	long := strings.Repeat("1;", longestQuestion)
	if got := string(filter.without([]byte(long))); got != "\x1b[6"+long {
		t.Fatalf("%q arrives after a long sequence", got)
	}
	filter.without([]byte("\x1b]11;"))
	if got := string(filter.rest()); got != "\x1b]11;" || filter.rest() != nil {
		t.Fatalf("%q is left at the end", got)
	}
}

func TestModesThatTmuxDoesNotTellAreNoted(t *testing.T) {
	t.Parallel()
	var noted []string
	filter := questions{changed: func(mode string, isOn bool) { noted = append(noted, fmt.Sprint(mode, isOn)) }}
	filter.without([]byte("\x1b[?1049;2004h\x1b[?1004h\x1b[?2004l\x1b[2004h\x1bc"))
	if want := []string{"2004true", "1004true", "2004false", "2004false", "1004false"}; !slices.Equal(noted, want) {
		t.Fatalf("noted %v, want %v", noted, want)
	}
}

func TestVersionsAreRead(t *testing.T) {
	t.Parallel()
	for printed, want := range map[string]string{
		"tmux 3.3a\n": "3.3", "3.7b": "3.7", "tmux next-3.8": "3.8", "tmux 10.12": "10.12", "tmux master": "", "": "", "openbsd-7.5": "",
	} {
		found, isKnown := versionOf(printed)
		got := ""
		if isKnown {
			got = fmt.Sprintf("%d.%d", found.major, found.minor)
		}
		if got != want {
			t.Errorf("%q is read as %q, want %q", printed, got, want)
		}
	}
}
