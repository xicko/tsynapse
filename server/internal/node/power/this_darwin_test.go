package power

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestThisMacSaysWhoUsesItsScreen(t *testing.T) {
	t.Parallel()
	offer := thisComputer().Look(t.Context())
	if len(offer.Actions)+len(offer.Missing) != len(nodelink.PowerActions) || reasonFor(offer, nodelink.PowerLock) == errMacSilent.Error() {
		t.Fatalf("offer = %+v", offer)
	}
}
