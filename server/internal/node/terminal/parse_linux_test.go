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
