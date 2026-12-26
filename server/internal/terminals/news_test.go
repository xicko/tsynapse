//go:build darwin || linux

package terminals

import (
	"net/http"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/events"
)

func (c *computer) news() int {
	told := 0
	for _, published := range c.fixture.Events.Published() {
		if published == events.TerminalsUpdated {
			told++
		}
	}
	return told
}

func (c *computer) tells(what string, change func(), holds func(listed []Terminal) bool) {
	c.t.Helper()
	before := c.news()
	change()
	until.True(c.t, "the hub tells that "+what, func() bool {
		return c.news() > before && holds(coretest.Decode[TerminalList](c.t, c.request(me, http.MethodGet, "/terminals", nil, http.StatusOK)).Items)
	})
}

func TestEveryChangeOfTheListIsTold(t *testing.T) {
	t.Parallel()
	computer := newComputer(t, family+`echo ready; read line; exit 3`)
	var id string
	computer.tells("a terminal is open", func() { id = computer.openShell() }, func(listed []Terminal) bool {
		return len(listed) == 1 && !listed[0].Away && !listed[0].Ended
	})
	watching, _ := computer.joinWithWindow(id, largestWindow)
	watching.waitFor("ready")
	computer.tells("its computer is away", computer.unlink, func(listed []Terminal) bool { return len(listed) == 1 && listed[0].Away })
	watching.waitForNotice(`{"node":"away"}`)
	computer.tells("its computer is back", computer.link, func(listed []Terminal) bool { return len(listed) == 1 && !listed[0].Away })
	watching.waitForNotice(`{"node":"linked"}`)
	computer.tells("its shell is over", func() { watching.send(websocket.MessageBinary, "\n") }, func(listed []Terminal) bool {
		return len(listed) == 1 && listed[0].Ended && !listed[0].Away
	})
	computer.tells("it is closed", func() {
		computer.request(me, http.MethodDelete, "/terminals/"+id, nil, http.StatusNoContent)
	}, func(listed []Terminal) bool { return len(listed) == 0 })
}
