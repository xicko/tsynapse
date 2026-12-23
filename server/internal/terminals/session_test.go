package terminals

import (
	"testing"
	"time"
)

func TestWhenTheHubGivesATerminalUp(t *testing.T) {
	t.Parallel()
	now := time.Date(2026, 12, 23, 12, 0, 0, 0, time.UTC)
	ago := func(hours float64) time.Time { return now.Add(-time.Duration(hours * float64(time.Hour))) }
	for name, testCase := range map[string]struct {
		session *session
		want    bool
	}{
		"in use on an older node":           {&session{leftAt: ago(100), viewer: &viewer{}}, false},
		"left on an older node":             {&session{leftAt: ago(23)}, false},
		"left on an older node for a day":   {&session{leftAt: ago(24)}, true},
		"left on a node that keeps it":      {&session{leftAt: ago(100), isKept: true}, false},
		"ended and not seen":                {&session{leftAt: ago(0.9), isKept: true, ending: &ending{}}, false},
		"ended and not seen for an hour":    {&session{leftAt: ago(1), isKept: true, ending: &ending{}}, true},
		"ended and on a screen":             {&session{leftAt: ago(9), isKept: true, ending: &ending{}, viewer: &viewer{}}, false},
		"on a node that is away":            {&session{leftAt: ago(100), isKept: true, awaySince: ago(23)}, false},
		"on a node that is away for a day":  {&session{leftAt: ago(1), isKept: true, awaySince: ago(24)}, true},
		"away for a day in front of a user": {&session{isKept: true, awaySince: ago(24), viewer: &viewer{}}, true},
	} {
		if got := testCase.session.abandon(now, defaultLimits); got != testCase.want {
			t.Errorf("%s: given up = %t, want %t", name, got, testCase.want)
		}
		if _, refusal := testCase.session.attach(&viewer{}); (refusal != nil) != testCase.want {
			t.Errorf("%s: a new socket was refused with %v", name, refusal)
		}
	}
}
