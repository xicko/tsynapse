package mocklocations

import (
	"math"
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	repeatOnce  = "once"
	repeatLoop  = "loop"
	repeatShift = "back-and-forth"

	earthRadius = 6_371_008.8
	halfTurn    = 180.0
	fullTurn    = 360.0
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
	length := lengthOf(way)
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
		leg := metersBetween(from, to)
		if leg == 0 {
			continue
		}
		bearing = bearingOf(from, to)
		if travelled < begun+leg {
			return between(from, to, (travelled-begun)/leg), bearing
		}
		begun += leg
	}
	return way[len(way)-1], bearing
}

func lengthOf(way []core.GeoPoint) float64 {
	length := 0.0
	for index := 1; index < len(way); index++ {
		length += metersBetween(way[index-1], way[index])
	}
	return length
}

func metersBetween(from, to core.GeoPoint) float64 {
	latitude := math.Sin(radians(to.Latitude-from.Latitude) / 2)
	longitude := math.Sin(radians(to.Longitude-from.Longitude) / 2)
	part := latitude*latitude + math.Cos(radians(from.Latitude))*math.Cos(radians(to.Latitude))*longitude*longitude
	return 2 * earthRadius * math.Asin(min(1, math.Sqrt(part)))
}

func bearingOf(from, to core.GeoPoint) float64 {
	fromLatitude, toLatitude, turn := radians(from.Latitude), radians(to.Latitude), radians(to.Longitude-from.Longitude)
	east := math.Sin(turn) * math.Cos(toLatitude)
	north := math.Cos(fromLatitude)*math.Sin(toLatitude) - math.Sin(fromLatitude)*math.Cos(toLatitude)*math.Cos(turn)
	return math.Mod(math.Atan2(east, north)*halfTurn/math.Pi+fullTurn, fullTurn)
}

func between(from, to core.GeoPoint, part float64) core.GeoPoint {
	turn := wrapped(to.Longitude - from.Longitude)
	return core.GeoPoint{
		Latitude:  from.Latitude + (to.Latitude-from.Latitude)*part,
		Longitude: wrapped(from.Longitude + turn*part),
	}
}

func wrapped(longitude float64) float64 {
	switch {
	case longitude > halfTurn:
		return longitude - fullTurn
	case longitude < -halfTurn:
		return longitude + fullTurn
	default:
		return longitude
	}
}

func radians(degrees float64) float64 { return degrees * math.Pi / halfTurn }
