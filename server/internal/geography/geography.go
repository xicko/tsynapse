package geography

import (
	"math"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	earthRadius = 6_371_008.8
	halfTurn    = 180.0
	fullTurn    = 360.0
)

func Length(way []core.GeoPoint) float64 {
	length := 0.0
	for index := 1; index < len(way); index++ {
		length += Meters(way[index-1], way[index])
	}
	return length
}

func Meters(from, to core.GeoPoint) float64 {
	latitude := math.Sin(radians(to.Latitude-from.Latitude) / 2)
	longitude := math.Sin(radians(to.Longitude-from.Longitude) / 2)
	part := latitude*latitude + math.Cos(radians(from.Latitude))*math.Cos(radians(to.Latitude))*longitude*longitude
	return 2 * earthRadius * math.Asin(min(1, math.Sqrt(part)))
}

func Bearing(from, to core.GeoPoint) float64 {
	fromLatitude, toLatitude, turn := radians(from.Latitude), radians(to.Latitude), radians(to.Longitude-from.Longitude)
	east := math.Sin(turn) * math.Cos(toLatitude)
	north := math.Cos(fromLatitude)*math.Sin(toLatitude) - math.Sin(fromLatitude)*math.Cos(toLatitude)*math.Cos(turn)
	return math.Mod(math.Atan2(east, north)*halfTurn/math.Pi+fullTurn, fullTurn)
}

func Between(from, to core.GeoPoint, part float64) core.GeoPoint {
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
