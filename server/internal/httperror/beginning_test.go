package httperror

import "testing"

func TestAMessageBeginsWithALargeLetterUnlessANameIsWrittenSmall(t *testing.T) {
	for message, want := range map[string]string{
		"the phone is asleep":                       "The phone is asleep",
		"wake-on-LAN is turned off in the settings": "Wake-on-LAN is turned off in the settings",
		"The hub is stopping":                       "The hub is stopping",
		"éclair is gone":                            "Éclair is gone",
		"adb: no answer":                            "adb: no answer",
		"tmux does not answer in time":              "tmux does not answer in time",
		"macOS protects this folder":                "macOS protects this folder",
		"work/app is not a folder":                  "work/app is not a folder",
		"8 agents already run on this computer":     "8 agents already run on this computer",
		"":                                          "",
	} {
		if got := BeginLarge(message); got != want {
			t.Errorf("BeginLarge(%q) = %q, want %q", message, got, want)
		}
	}
}
