package core

import "testing"

func TestShortNameKeepsTheFirstLabel(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]string{
		"desk.example.ts.net": "desk",
		"desk":                "desk",
		".odd":                ".odd",
		"":                    "",
	} {
		if got := ShortName(name); got != want {
			t.Errorf("ShortName(%q) = %q, want %q", name, got, want)
		}
	}
}
