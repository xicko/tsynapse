package hub

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xicko/tsynapse/server/internal/until"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/vitals"
)

func TestAPhoneSeesHowBusyAComputerIs(t *testing.T) {
	t.Parallel()
	joined := newTailnet(t, config.Hub{Environment: config.Production, TailscaleSocket: serveTailscale(t, laptop)})
	if _, err := joined.hub.database.Exec(t.Context(),
		"INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ($1, $2, $2, 'linux', '{100.64.0.8}', true)", desk.DeviceID, desk.DeviceName); err != nil {
		t.Fatal(err)
	}
	ask := func() *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		joined.handlerFor(owner).ServeHTTP(recorder, requestTo(t, http.MethodGet, "/devices/"+desk.DeviceID+"/vitals", ""))
		return recorder
	}
	coretest.WantStatus(t, ask().Code, http.StatusServiceUnavailable)
	startNode(t, joined.handlerFor(desk), sleepyExecutor{})
	until.True(t, "the computer answers", func() bool { return ask().Code == http.StatusOK })
	read := coretest.Decode[vitals.ComputerVitals](t, ask().Body.Bytes())
	if read.Processor == nil || read.Processor.Count == 0 || read.Memory == nil || read.Memory.UsedBytes >= read.Memory.TotalBytes || read.UptimeSeconds == nil || read.Seconds < 1 {
		t.Fatalf("the phone sees %+v", read)
	}
}
