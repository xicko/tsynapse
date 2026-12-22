package terminal

import "testing"

func TestStateComesAfterTheProcessName(t *testing.T) {
	for details, want := range map[string]byte{
		"12 (sleep) S 1 12 12": 'S',
		"13 (a) Z) Z 1 13 13":  'Z',
		"14 (cut":              0,
		"15 (cut)":             0,
		"":                     0,
	} {
		if got := stateOf([]byte(details)); got != want {
			t.Errorf("stateOf(%q) = %q, want %q", details, got, want)
		}
	}
}

func TestShellIsTheLastFieldOfTheAccount(t *testing.T) {
	for entry, want := range map[string]string{
		"me:x:1000:1000:Me,,,:/home/me:/usr/bin/fish\n": "/usr/bin/fish",
		"me:x:1000:1000:Me:/home/me:\n":                 "",
		"broken":                                        "",
		"":                                              "",
	} {
		if got := shellFrom(entry); got != want {
			t.Errorf("shellFrom(%q) = %q, want %q", entry, got, want)
		}
	}
}
