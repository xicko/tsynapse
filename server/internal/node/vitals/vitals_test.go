package vitals

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/shirou/gopsutil/v4/net"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheTemperatureIsThatOfTheProcessor(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		found          []stat
		celsius, limit float64
	}{
		"an Intel laptop": {
			found: []stat{
				{SensorKey: "acpitz", Temperature: 27.8, Critical: 119},
				{SensorKey: "nvme_composite", Temperature: 71, Critical: 84.8},
				{SensorKey: "coretemp_package_id_0", Temperature: 58, High: 100, Critical: 100},
				{SensorKey: "coretemp_core_0", Temperature: 61, High: 100, Critical: 100},
			},
			celsius: 61, limit: 100,
		},
		"an AMD desktop whose first sensor counts 20 degrees too much": {
			found:   []stat{{SensorKey: "k10temp_tctl", Temperature: 79}, {SensorKey: "k10temp_tdie", Temperature: 59}, {SensorKey: "amdgpu_edge", Temperature: 80}},
			celsius: 59,
		},
		"a small board":  {found: []stat{{SensorKey: "cpu_thermal", Temperature: 48.3}}, celsius: 48.3},
		"an Apple chip":  {found: []stat{{SensorKey: "PMU tdie1", Temperature: 44}, {SensorKey: "PMU tdie7", Temperature: 52}, {SensorKey: "gas gauge battery", Temperature: 31}}, celsius: 52},
		"an Intel Mac":   {found: []stat{{SensorKey: "TA0P", Temperature: 35}, {SensorKey: "TC0D", Temperature: 0}, {SensorKey: "TC0P", Temperature: 63}}, celsius: 63},
		"only a disk":    {found: []stat{{SensorKey: "nvme_composite", Temperature: 41}}},
		"broken numbers": {found: []stat{{SensorKey: "coretemp_core_0", Temperature: 0}, {SensorKey: "coretemp_core_1", Temperature: 255}}},
		"a limit that cannot be one": {
			found: []stat{{SensorKey: "coretemp_core_0", Temperature: 50, Critical: 65261}}, celsius: 50,
		},
		"nothing": {},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			read := (&heat{}).ofProcessor(test.found)
			switch {
			case test.celsius == 0 && read != nil:
				t.Errorf("it is %+v and should be not available", *read)
			case test.celsius != 0 && (read == nil || read.Celsius != test.celsius || read.LimitCelsius != test.limit):
				t.Errorf("it is %+v, not %v with the limit %v", read, test.celsius, test.limit)
			}
		})
	}
}

func TestAZoneThatNeverMovesIsNoTemperature(t *testing.T) {
	t.Parallel()
	zone := func(celsius float64) []stat {
		return []stat{{SensorKey: `\_TZ.TZ00`, Temperature: celsius}}
	}
	var warmth heat
	for range 3 {
		if read := warmth.ofProcessor(zone(27.8)); read != nil {
			t.Fatalf("a fixed number counts as %+v", *read)
		}
	}
	if read := warmth.ofProcessor(zone(41)); read == nil || read.Celsius != 41 {
		t.Fatalf("a zone that moves gives %+v", read)
	}
	if read := warmth.ofProcessor(zone(41)); read == nil {
		t.Fatal("a zone that moved once does not count any more")
	}
}

func TestTheTrafficOnlyGrows(t *testing.T) {
	t.Parallel()
	card := func(name string, received, sent uint64) net.IOCountersStat {
		return net.IOCountersStat{Name: name, BytesRecv: received, BytesSent: sent}
	}
	var counted traffic
	for step, want := range []struct {
		counters       []net.IOCountersStat
		received, sent int64
	}{
		{[]net.IOCountersStat{card("eth0", 5000, 900)}, 0, 0},
		{[]net.IOCountersStat{card("eth0", 5100, 910), card("wlan0", 70000, 70000)}, 100, 10},
		{[]net.IOCountersStat{card("wlan0", 70005, 70001)}, 105, 11},
		{[]net.IOCountersStat{card("eth0", 40, 4), card("wlan0", 3, 3)}, 105, 11},
		{[]net.IOCountersStat{card("eth0", 60, 5), card("wlan0", 3, 3)}, 125, 12},
	} {
		counted.add(want.counters)
		if counted.received != want.received || counted.sent != want.sent {
			t.Fatalf("after step %d it is %d and %d, not %d and %d", step, counted.received, counted.sent, want.received, want.sent)
		}
	}
}

func TestWhatTheSystemRefusesIsLeftOutAndSaidOnce(t *testing.T) {
	t.Parallel()
	var log bytes.Buffer
	refused := errors.New("not on this system")
	meter := New(slog.New(slog.NewTextHandler(&log, nil)))
	meter.computer = func(context.Context) (processes.Computer, error) { return processes.Computer{}, refused }
	meter.counters = func(context.Context) ([]net.IOCountersStat, error) { return nil, refused }
	meter.uptime = func(context.Context) (uint64, error) { return 60, nil }
	meter.heat.ask = func(context.Context) ([]stat, error) { return nil, refused }
	for range 3 {
		read := meter.read(t.Context())
		if read.Processor != nil || read.Memory != nil || read.Network != nil || read.Temperature != nil || read.UptimeSeconds != 60 {
			t.Fatalf("it reads %+v", read)
		}
	}
	if said := strings.Count(log.String(), "cannot be read"); said != 1 {
		t.Errorf("it says so %d times:\n%s", said, log.String())
	}
}

func TestThisComputerCanBeRead(t *testing.T) {
	t.Parallel()
	read := New(slog.New(slog.DiscardHandler)).read(t.Context())
	if read.Processor == nil || read.Processor.Count == 0 || read.Memory == nil || read.Memory.UsedBytes <= 0 || read.UptimeSeconds <= 0 {
		t.Errorf("it reads %+v", read)
	}
}

func BenchmarkTheStateOfThisComputer(b *testing.B) {
	meter := New(slog.New(slog.NewTextHandler(b.Output(), nil)))
	var read nodelink.Vitals
	for b.Loop() {
		read = meter.read(b.Context())
	}
	text, err := json.Marshal(read)
	if err != nil {
		b.Fatal(err)
	}
	b.Logf("%d answers, the last one is %s", b.N, text)
}
