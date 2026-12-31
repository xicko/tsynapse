package maps

import (
	"math"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/geography"
)

type stretch struct{ from, to int }

func simpler(way []core.GeoPoint, tolerance float64) []core.GeoPoint {
	isKept := make([]bool, len(way))
	isKept[0], isKept[len(way)-1] = true, true
	for open := []stretch{{0, len(way) - 1}}; len(open) > 0; {
		one := open[len(open)-1]
		open = open[:len(open)-1]
		farthest, distance := 0, tolerance
		for index := one.from + 1; index < one.to; index++ {
			if away := awayFrom(way[index], way[one.from], way[one.to]); away > distance {
				farthest, distance = index, away
			}
		}
		if farthest > 0 {
			isKept[farthest] = true
			open = append(open, stretch{one.from, farthest}, stretch{farthest, one.to})
		}
	}
	var kept []core.GeoPoint
	for index, point := range way {
		if isKept[index] {
			kept = append(kept, point)
		}
	}
	return kept
}

func awayFrom(point, from, to core.GeoPoint) float64 {
	narrowed := math.Cos(from.Latitude * math.Pi / 180)
	x, y := (to.Longitude-from.Longitude)*narrowed, to.Latitude-from.Latitude
	part := 0.0
	if squared := x*x + y*y; squared > 0 {
		part = ((point.Longitude-from.Longitude)*narrowed*x + (point.Latitude-from.Latitude)*y) / squared
	}
	return geography.Meters(point, geography.Between(from, to, max(0, min(1, part))))
}
