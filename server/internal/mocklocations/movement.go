package mocklocations

import (
	"math"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/geography"
)

const (
	repeatOnce  = "once"
	repeatLoop  = "loop"
	repeatShift = "back-and-forth"
)

type movement struct {
	points          []core.GeoPoint
	metersPerSecond float64
	repeat          string
	isPaused        bool
	travelled       float64
	since           time.Time
}

type position struct {
	core.GeoPoint
	Bearing         float64
	MetersPerSecond float64
	Travelled       float64
	IsAtEnd         bool
}

func (m movement) at(now time.Time) position {
	way := m.way()
	length := geography.Length(way)
	if length == 0 {
		return position{GeoPoint: way[0], IsAtEnd: true}
	}
	speed := m.metersPerSecond
	if m.isPaused {
		speed = 0
	}
	travelled := m.travelled + speed*max(0, now.Sub(m.since).Seconds())
	isAtEnd := m.repeat == repeatOnce && travelled >= length
	switch {
	case isAtEnd:
		travelled, speed = length, 0
	case m.repeat != repeatOnce:
		travelled = math.Mod(travelled, length)
	}
	point, bearing := along(way, travelled)
	return position{GeoPoint: point, Bearing: bearing, MetersPerSecond: speed, Travelled: travelled, IsAtEnd: isAtEnd}
}

func (m movement) way() []core.GeoPoint {
	switch m.repeat {
	case repeatLoop:
		return append(slices.Clone(m.points), m.points[0])
	case repeatShift:
		back := slices.Clone(m.points[:len(m.points)-1])
		slices.Reverse(back)
		return slices.Concat(m.points, back)
	default:
		return m.points
	}
}

func along(way []core.GeoPoint, travelled float64) (point core.GeoPoint, bearing float64) {
	begun := 0.0
	for index := 1; index < len(way); index++ {
		from, to := way[index-1], way[index]
		leg := geography.Meters(from, to)
		if leg == 0 {
			continue
		}
		bearing = geography.Bearing(from, to)
		if travelled < begun+leg {
			return geography.Between(from, to, (travelled-begun)/leg), bearing
		}
		begun += leg
	}
	return way[len(way)-1], bearing
}
