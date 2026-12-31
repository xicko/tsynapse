package mocklocations

import (
	"math"
	"os"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/geography"
)

func TestAPhoneMovesAsTheExamplesSay(t *testing.T) {
	t.Parallel()
	source, err := os.ReadFile("testdata/movement.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, example := range coretest.Decode[[]struct {
		Name            string
		Points          []core.GeoPoint
		MetersPerSecond float64
		Repeat          string
		IsPaused        bool
		Travelled       float64
		Since           time.Time
		Now             time.Time
		Length          float64
		Position        struct {
			core.GeoPoint
			Bearing         float64
			MetersPerSecond float64
			Travelled       float64
			IsAtEnd         bool
		}
	}](t, source) {
		moving := movement{
			points: example.Points, metersPerSecond: example.MetersPerSecond, repeat: example.Repeat, isPaused: example.IsPaused,
			travelled: example.Travelled, since: example.Since,
		}
		got, want := moving.at(example.Now), example.Position
		if length := geography.Length(moving.way()); math.Abs(length-example.Length) > 0.01 {
			t.Errorf("%s: the way is %f m long, want %f", example.Name, length, example.Length)
		}
		if math.Abs(got.Latitude-want.Latitude) > 1e-7 || math.Abs(got.Longitude-want.Longitude) > 1e-7 || math.Abs(got.Bearing-want.Bearing) > 0.001 ||
			math.Abs(got.Travelled-want.Travelled) > 0.01 || got.MetersPerSecond != want.MetersPerSecond || got.IsAtEnd != want.IsAtEnd {
			t.Errorf("%s: the phone is at %+v, want %+v", example.Name, got, want)
		}
	}
}
