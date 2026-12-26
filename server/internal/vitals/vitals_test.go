package vitals

import (
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/database/databasetest"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/vitals/store"
)

var noon = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func started() *time.Time {
	at := noon.Add(-time.Hour)
	return &at
}

func toldAt(seconds, busy, received int64) nodelink.Vitals {
	return nodelink.Vitals{
		CountedSince: *started(), AtMillis: seconds * 1000, UptimeSeconds: 7200,
		Processor:   &nodelink.ProcessorVitals{Count: 8, BusyMillis: busy, RestedMillis: seconds*8000 - busy},
		Memory:      &nodelink.MemoryVitals{UsedBytes: 4 << 30, TotalBytes: 16 << 30},
		Temperature: &nodelink.TemperatureVitals{Celsius: 61.26, LimitCelsius: 100},
		Network:     &nodelink.NetworkVitals{ReceivedBytes: received, SentBytes: 0},
	}
}

func TestTheSharesAreTheMeanBetweenTwoAnswers(t *testing.T) {
	t.Parallel()
	read := between(toldAt(100, 1000, 500), toldAt(110, 21000, 20500))
	if read.Seconds != 10 || read.Processor.Percent != 25 || read.Processor.Count != 8 {
		t.Errorf("the processor is %+v over %v seconds", read.Processor, read.Seconds)
	}
	if read.Network.ReceivedPerSecond != 2000 || read.Network.SentPerSecond != 0 {
		t.Errorf("the network is %+v", read.Network)
	}
	if read.Temperature.Celsius != 61.3 || *read.Temperature.LimitCelsius != 100 || *read.UptimeSeconds != 7200 {
		t.Errorf("the rest is %+v", read)
	}
}

func TestWhatAComputerDoesNotSayIsMissingAndNotZero(t *testing.T) {
	t.Parallel()
	silent := between(nodelink.Vitals{CountedSince: *started()}, nodelink.Vitals{CountedSince: *started(), AtMillis: 3000})
	if silent.Processor != nil || silent.Memory != nil || silent.Temperature != nil || silent.Network != nil || silent.UptimeSeconds != nil {
		t.Errorf("a computer that says nothing has %+v", silent)
	}
	restarted := toldAt(5, 100, 100)
	restarted.CountedSince = noon
	fresh := between(toldAt(100, 1000, 500), restarted)
	if fresh.Processor != nil || fresh.Network != nil || fresh.Memory == nil {
		t.Errorf("after a new start of the node it has %+v", fresh)
	}
}

type bench struct {
	fixture  *coretest.Fixture
	service  *Service
	database *pgxpool.Pool
	now      time.Time
}

func newBench(t *testing.T, answer coretest.NodeHandler) *bench {
	t.Helper()
	database := databasetest.New(t)
	if _, err := database.Exec(t.Context(), "INSERT INTO devices (id, name, hostname, os, addresses, online) VALUES ('nDESK', 'desk', 'desk', 'linux', '{}', true)"); err != nil {
		t.Fatal(err)
	}
	b := &bench{fixture: coretest.New(database), database: database, now: noon}
	b.fixture.Dependencies.Now = func() time.Time { return b.now }
	b.fixture.Devices.Items = []core.Device{{ID: "nDESK", Name: "desk"}}
	b.fixture.Nodes.Linked = []string{"nDESK"}
	if answer != nil {
		b.fixture.Nodes.Handlers[nodelink.MethodVitals] = answer
	}
	b.service = New(b.fixture.Dependencies)
	return b
}

func TestTheHistoryHasEveryMinuteOnce(t *testing.T) {
	t.Parallel()
	var asked atomic.Int64
	b := newBench(t, func(string, any) (any, error) {
		turn := asked.Add(1)
		return toldAt(60*turn, 48000*turn, 6000*turn), nil
	})
	for _, minute := range []time.Duration{-1, 0, 0} {
		if err := b.service.keep(t.Context(), noon.Add(minute*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	kept := coretest.Decode[VitalHistory](t, api.Get("/devices/nDESK/vital-history?minutes=5").Body.Bytes())
	if len(kept.Items) != 2 {
		t.Fatalf("the history has %+v", kept.Items)
	}
	first, second := kept.Items[0], kept.Items[1]
	if first.Processor != nil || first.ReceivedPerSecond != nil || *first.Memory != 25 {
		t.Errorf("the first minute has %+v", first)
	}
	if *second.Processor != 10 || *second.ReceivedPerSecond != 100 || *second.Temperature != 61.3 || !second.Minute.Equal(noon) {
		t.Errorf("the second minute has %+v", second)
	}
	coretest.WantStatus(t, api.Get("/devices/nOTHER/vital-history").Code, http.StatusNotFound)
}

func TestALongTimeIsToldInSteps(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	for age, processor := range map[time.Duration]*float32{0: share(10), 9: share(30), 10: nil, 11: share(50), 40: nil} {
		if err := b.service.queries.SaveMinute(t.Context(), store.SaveMinuteParams{DeviceID: "nDESK", Minute: noon.Add(-age * time.Minute), Processor: processor}); err != nil {
			t.Fatal(err)
		}
	}
	api := coretest.Serve(t, b.service, coretest.Caller)
	kept := coretest.Decode[VitalHistory](t, api.Get("/devices/nDESK/vital-history?minutes=10080&step=10").Body.Bytes())
	if len(kept.Items) != 3 {
		t.Fatalf("the history has %+v", kept.Items)
	}
	long, before, latest := kept.Items[0], kept.Items[1], kept.Items[2]
	if long.Processor != nil || !long.Minute.Equal(noon.Add(-40*time.Minute)) || long.ReceivedPerSecond != nil {
		t.Errorf("a step without a word about the processor has %+v", long)
	}
	if *before.Processor != 50 || !before.Minute.Equal(noon.Add(-10*time.Minute)) {
		t.Errorf("the step before has %+v", before)
	}
	if *latest.Processor != 20 || !latest.Minute.Equal(noon) {
		t.Errorf("the latest step has %+v", latest)
	}
	coretest.WantStatus(t, api.Get("/devices/nDESK/vital-history?minutes=10080").Code, http.StatusUnprocessableEntity)
}

func TestOnlyTheOwnerSeesWhenAComputerIsBusy(t *testing.T) {
	t.Parallel()
	b := newBench(t, func(string, any) (any, error) { return toldAt(100, 1000, 0), nil })
	for name, test := range map[string]struct {
		owner  string
		caller identity.Caller
		status int
	}{
		"the owner":                           {owner: "Me@example.com", caller: coretest.Caller, status: http.StatusOK},
		"somebody else":                       {owner: "you@example.com", caller: coretest.Caller, status: http.StatusForbidden},
		"a device with a tag":                 {owner: "me@example.com", caller: identity.Caller{DeviceID: "n2", Tags: []string{"tag:server"}}, status: http.StatusForbidden},
		"a person, for a computer with a tag": {caller: coretest.Caller, status: http.StatusOK},
		"a tag, for a computer with a tag":    {caller: identity.Caller{DeviceID: "n2", Tags: []string{"tag:server"}}, status: http.StatusForbidden},
	} {
		b.fixture.Devices.Items[0].OwnerLogin = test.owner
		api := coretest.Serve(t, b.service, test.caller)
		if code := api.Get("/devices/nDESK/vital-history").Code; code != test.status {
			t.Errorf("%s gets %d for the history", name, code)
		}
		if code := api.Get("/devices/nDESK/vitals").Code; (code == http.StatusForbidden) != (test.status == http.StatusForbidden) {
			t.Errorf("%s gets %d for the present", name, code)
		}
	}
}

func TestOldMinutesLeaveByAgeAndByNumber(t *testing.T) {
	t.Parallel()
	b := newBench(t, nil)
	for _, age := range []time.Duration{0, time.Minute, 2 * time.Minute, keepFor + time.Minute} {
		if err := b.service.queries.SaveMinute(t.Context(), store.SaveMinuteParams{DeviceID: "nDESK", Minute: noon.Add(-age)}); err != nil {
			t.Fatal(err)
		}
	}
	count := func() (rows int) {
		if err := b.database.QueryRow(t.Context(), "SELECT count(*) FROM device_vitals").Scan(&rows); err != nil {
			t.Fatal(err)
		}
		return rows
	}
	if err := b.service.clean(t.Context(), noon); err != nil {
		t.Fatal(err)
	}
	if rows := count(); rows != 3 {
		t.Errorf("%d minutes stay after 7 days", rows)
	}
	if err := b.service.queries.DeleteOldMinutes(t.Context(), store.DeleteOldMinutesParams{KeptFrom: noon.Add(-keepFor), AtMost: 2}); err != nil {
		t.Fatal(err)
	}
	if rows := count(); rows != 2 {
		t.Errorf("%d minutes stay when 2 may", rows)
	}
}

func TestTwoWhoLookAtOnceAskTheComputerOnce(t *testing.T) {
	t.Parallel()
	var asked atomic.Int64
	b := newBench(t, func(string, any) (any, error) {
		turn := asked.Add(1)
		return toldAt(100+turn, 4000*turn, 0), nil
	})
	api := coretest.Serve(t, b.service, coretest.Caller)
	for range 2 {
		answer := api.Get("/devices/nDESK/vitals")
		coretest.WantStatus(t, answer.Code, http.StatusOK)
		if read := coretest.Decode[ComputerVitals](t, answer.Body.Bytes()); read.Processor.Percent != 50 {
			t.Fatalf("the processor is %+v", read.Processor)
		}
	}
	if asked.Load() != 2 {
		t.Errorf("the computer was asked %d times", asked.Load())
	}
}

func TestAComputerThatCannotAnswerSaysWhy(t *testing.T) {
	t.Parallel()
	b := newBench(t, func(string, any) (any, error) {
		return nil, nodelink.Errorf(nodelink.CodeUnknownMethod, "unknown")
	})
	api := coretest.Serve(t, b.service, coretest.Caller)
	coretest.WantStatus(t, api.Get("/devices/nDESK/vitals").Code, http.StatusConflict)
	coretest.WantStatus(t, api.Get("/devices/nOTHER/vitals").Code, http.StatusNotFound)
	delete(b.fixture.Nodes.Handlers, nodelink.MethodVitals)
	coretest.WantStatus(t, api.Get("/devices/nDESK/vitals").Code, http.StatusServiceUnavailable)
}

func TestAComputerIsAlwaysOnWhenItsMinutesSaySo(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		days, onHours int
		want          bool
	}{
		"never off":                {days: 7, onHours: 24, want: true},
		"off every night":          {days: 7, onHours: 16},
		"known for only two days":  {days: 2, onHours: 24},
		"never off for three days": {days: 3, onHours: 24, want: true},
		"nothing is known":         {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			b := newBench(t, nil)
			if _, err := b.database.Exec(t.Context(),
				"INSERT INTO device_vitals (device_id, minute) SELECT 'nDESK', $1::timestamptz - make_interval(mins => n) FROM generate_series(0, $2 * 1440) n WHERE n % 1440 <= $3 * 60",
				noon, test.days, test.onHours); err != nil {
				t.Fatal(err)
			}
			if is, err := b.service.WasAlwaysOn(t.Context(), "nDESK", noon); err != nil || is != test.want {
				t.Errorf("it says %t, %v", is, err)
			}
		})
	}
}
