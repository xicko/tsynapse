package comeback

import (
	"errors"
	"testing"

	"golang.org/x/sys/windows/svc"
)

func TestAServiceIsWaitedForUntilItRunsOrStops(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		states []svc.State
		want   error
	}{
		"one that needs a moment":  {states: []svc.State{svc.StartPending, svc.StartPending, svc.Running}},
		"one that breaks at start": {states: []svc.State{svc.StartPending, svc.Stopped}, want: errStopped},
	} {
		left := test.states
		err := untilItRuns(t.Context(), func() (svc.Status, error) {
			now := left[0]
			left = left[1:]
			return svc.Status{State: now}, nil
		})
		if !errors.Is(err, test.want) || len(left) != 0 {
			t.Errorf("%s gives %v and was not asked %d times", name, err, len(left))
		}
	}
}
