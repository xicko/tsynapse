package wake

import (
	"context"
	"errors"
	"testing"

	"tailscale.com/ipn"
)

type preferences struct {
	kept *ipn.Prefs
	err  error
}

func (p preferences) GetPrefs(context.Context) (*ipn.Prefs, error) { return p.kept, p.err }

func TestWhetherTailscaleNeedsSomeoneIn(t *testing.T) {
	for name, test := range map[string]struct {
		tailscale preferences
		want      bool
	}{
		"connects only with a login": {preferences{kept: &ipn.Prefs{}}, true},
		"connects by itself":         {preferences{kept: &ipn.Prefs{ForceDaemon: true}}, false},
		"does not say":               {preferences{err: errors.New("not running")}, false},
	} {
		if needs := needsSomeoneIn(t.Context(), test.tailscale); needs != test.want {
			t.Errorf("%s: %v, want %v", name, needs, test.want)
		}
	}
}
