package account

import "testing"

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
