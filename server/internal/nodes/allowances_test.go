package nodes

import (
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheListOfWhatIsAllowedNamesGrantsAndTheSetting(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.trust("terminal:" + server.DeviceID)
	h.run()
	h.link(server, nodelink.CapabilityTerminal)
	h.link(laptop, nodelink.CapabilityAgent)
	allowed, err := h.service.Allowances(t.Context())
	if err != nil || len(allowed) != 1 || allowed[0].String() != "server may offer a shell." {
		t.Fatalf("allowed is %v, %v", allowed, err)
	}
	h.execute("INSERT INTO node_grants (node_id, capability, granted_by_login, granted_by_device, granted_by_name, granted_at) SELECT '" + server.DeviceID + "', unnest('{agent,adb}'::text[]), 'me@example.com', 'n2', 'phone', now()")
	allowed, err = h.service.Allowances(t.Context())
	if err != nil || len(allowed) != 1 || allowed[0].String() != "server may control phones over ADB, run coding agents and offer a shell." {
		t.Fatalf("allowed is %v, %v", allowed, err)
	}
}
