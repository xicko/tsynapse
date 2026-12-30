package hub

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
)

func TestEveryPartThatListensToComputersHearsThem(t *testing.T) {
	t.Parallel()
	built := newTailnet(t, config.Hub{Environment: config.Production, AllowedLogins: []string{"me@example.com"}}).hub.build()
	heard := built.heardByNodes()
	for _, module := range built.all() {
		if listener, listens := module.(core.LinkModule); listens && !slices.Contains(heard, listener) {
			t.Errorf("%T has answers for computers, but heardByNodes leaves it out", module)
		}
	}
}
