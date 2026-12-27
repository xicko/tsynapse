package vitals

import (
	"errors"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestWhatIsTooHot(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		device       core.Device
		felt         warmth
		level, keeps int32
	}{
		"above the limit of its sensor":   {felt: warmth{moments: 10, celsius: 100, limit: 100, processor: 90}, level: 1, keeps: 1},
		"warm at work":                    {felt: warmth{moments: 10, celsius: 88, limit: 100, processor: 90}},
		"warm at work, after it was hot":  {felt: warmth{moments: 10, celsius: 91, limit: 100, processor: 90}, keeps: 1},
		"warm with little to do":          {felt: warmth{moments: 10, celsius: 86, limit: 100, processor: 5}, level: 1, keeps: 1},
		"cool":                            {felt: warmth{moments: 10, celsius: 45, limit: 100, processor: 5}},
		"a chip that is made for 95 °C":   {felt: warmth{moments: 10, celsius: 95, processor: 100}, keeps: 1},
		"an Apple chip at work":           {device: core.Device{OS: "macOS"}, felt: warmth{moments: 10, celsius: 99, processor: 100}},
		"an Apple chip that is too hot":   {device: core.Device{OS: "macOS"}, felt: warmth{moments: 10, celsius: 111, processor: 100}, level: 1, keeps: 1},
		"hot, but only for a few minutes": {felt: warmth{moments: 7, celsius: 101, limit: 100, processor: 90}, keeps: 1},
	} {
		finding := aboutHeat(test.device, test.felt)
		if finding.Level != test.level || finding.Keeps != test.keeps || (finding.Title.String() != "") != (test.level > 0) {
			t.Errorf("%s: %+v", name, finding)
		}
	}
}

func TestAHotComputerIsFoundAfterTenMinutes(t *testing.T) {
	t.Parallel()
	celsius := 101.0
	b := newBench(t, func(string, any) (any, error) {
		return nodelink.Vitals{CountedSince: *started(), AtMillis: 1, Temperature: &nodelink.TemperatureVitals{Celsius: celsius, LimitCelsius: 100}}, nil
	})
	minutes := func(count int) core.Finding {
		t.Helper()
		for range count {
			b.now = b.now.Add(time.Minute)
			if err := b.service.keep(t.Context(), b.now); err != nil {
				t.Fatal(err)
			}
		}
		findings, err := b.service.lookAtHeat(t.Context())
		if err != nil || len(findings) != 1 {
			t.Fatalf("the look gives %+v, %v", findings, err)
		}
		return findings[0]
	}
	if _, err := b.service.lookAtHeat(t.Context()); !errors.Is(err, core.ErrTooEarly) {
		t.Fatalf("right after the start it says %v", err)
	}
	if hot := minutes(10); hot.Level != 1 || hot.Title.String() != "desk is too hot: 101 °C" {
		t.Fatalf("after 10 minutes it finds %+v", hot)
	}
	celsius = 50
	if cooler := minutes(10); cooler.Level != 0 || cooler.Keeps != 0 || cooler.Over.IsEmpty() {
		t.Fatalf("after it cooled down it finds %+v", cooler)
	}
	b.fixture.Nodes.Linked = nil
	b.now = b.now.Add(hotFor)
	if findings, err := b.service.lookAtHeat(t.Context()); err != nil || len(findings) != 0 {
		t.Fatalf("a computer that is off gives %+v, %v", findings, err)
	}
}
