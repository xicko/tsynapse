package vitals

import (
	"net/http"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestOnlyTheOwnerSeesWhichFolderGrew(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	since := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	told, failure := nodelink.GrownFolder{Folder: "~/Library/Browser\u202e/reports", Bytes: 72e9, Since: since}, error(nil)
	b.fixture.Nodes.Handlers = map[string]coretest.NodeHandler{
		nodelink.MethodGrownFolder: func(string, any) (any, error) { return told, failure },
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	const route = "/devices/nDESK/grown-folder"
	grown := coretest.Decode[GrownFolder](t, api.Get(route).Body.Bytes())
	if grown.Folder != "~/Library/Browser/reports" || grown.Bytes != 72e9 || grown.Since == nil || !grown.Since.Equal(since) {
		t.Errorf("the owner sees %+v", grown)
	}
	told = nodelink.GrownFolder{}
	if none := coretest.Decode[GrownFolder](t, api.Get(route).Body.Bytes()); none != (GrownFolder{}) {
		t.Errorf("when no folder stands out the answer is %+v", none)
	}
	failure = nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	coretest.WantStatus(t, api.Get(route).Code, http.StatusOK)
	b.fixture.Devices.Items[0].OwnerLogin = "you@example.com"
	coretest.WantStatus(t, api.Get(route).Code, http.StatusForbidden)
	if entries := b.fixture.Audit.Entries(); len(entries) != 0 {
		t.Errorf("the audit log has %+v", entries)
	}
}
