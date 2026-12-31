package maps

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/geography"
	"github.com/xicko/tsynapse/server/internal/shorten"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	mostPlaces      = 5
	longestName     = 300
	longestRoute    = 2000
	firstTolerance  = 1.0
	coordinateScale = 6
)

var (
	errPlacesOff = huma.Error409Conflict("the search for places is turned off on this hub")
	errRoutesOff = huma.Error409Conflict("routes along roads are turned off on this hub")
	errNoRoute   = huma.Error422UnprocessableEntity("no road leads through these points")

	openStreetMap = MapCredit{Text: "© OpenStreetMap", URL: "https://www.openstreetmap.org/copyright"}
	placesCredit  = []MapCredit{openStreetMap}
	routesCredit  = []MapCredit{openStreetMap, {Text: "FOSSGIS", URL: "https://routing.openstreetmap.de/about.html"}}
)

func (s *Service) findPlaces(ctx context.Context, input *PlacesInput) (*core.Output[MapPlaceList], error) {
	places, err := s.searchPlaces(ctx, input.Words)
	return &core.Output[MapPlaceList]{Body: places}, err
}

func (s *Service) searchPlaces(ctx context.Context, words string) (MapPlaceList, error) {
	server := s.dependencies.Config.MapPlacesURL
	if server == config.NoMapServer || server == "" {
		return MapPlaceList{}, errPlacesOff
	}
	words = strings.Join(strings.Fields(words), " ")
	language := wording.OfReader(ctx).Tag()
	return s.places.ask(ctx, language+" "+strings.ToLower(words), func(ctx context.Context) (MapPlaceList, error) {
		query := url.Values{"format": {"jsonv2"}, "limit": {strconv.Itoa(mostPlaces)}, "q": {words}}
		var found []struct {
			Name      string `json:"display_name"`
			Latitude  string `json:"lat"`
			Longitude string `json:"lon"`
		}
		status, err := s.ask(ctx, strings.TrimSuffix(server, "/")+"/search?"+query.Encode(), http.Header{"Accept-Language": {language + ", en;q=0.5"}}, &found)
		if err != nil {
			return MapPlaceList{}, err
		}
		if status != http.StatusOK {
			return MapPlaceList{}, s.silent(ctx, errStatus)
		}
		list := MapPlaceList{Items: []MapPlace{}, Credit: placesCredit}
		for _, place := range found[:min(len(found), mostPlaces)] {
			latitude, latitudeErr := strconv.ParseFloat(place.Latitude, 64)
			longitude, longitudeErr := strconv.ParseFloat(place.Longitude, 64)
			point := core.GeoPoint{Latitude: latitude, Longitude: longitude}
			if latitudeErr == nil && longitudeErr == nil && isOnEarth(point) && place.Name != "" {
				list.Items = append(list.Items, MapPlace{Name: shorten.Line(place.Name, longestName), GeoPoint: point})
			}
		}
		return list, nil
	})
}

func isOnEarth(point core.GeoPoint) bool {
	return point.Latitude >= -90 && point.Latitude <= 90 && point.Longitude >= -180 && point.Longitude <= 180
}

type road struct {
	route      MapRoute
	metersAway []float64
}

func (s *Service) findRoute(ctx context.Context, input *RouteInput) (*core.Output[MapRoute], error) {
	found, err := s.followRoads(ctx, input.Body.Points, input.Body.By)
	return &core.Output[MapRoute]{Body: found.route}, err
}

func (s *Service) followRoads(ctx context.Context, points []core.GeoPoint, by string) (road, error) {
	server := s.dependencies.Config.MapRoutesURL
	if server == config.NoMapServer || server == "" {
		return road{}, errRoutesOff
	}
	written := make([]string, 0, len(points))
	for _, point := range points {
		written = append(written, coordinate(point.Longitude)+","+coordinate(point.Latitude))
	}
	path := "/routed-" + by + "/route/v1/driving/" + strings.Join(written, ";")
	return s.routes.ask(ctx, path, func(ctx context.Context) (road, error) {
		var found struct {
			Code      string `json:"code"`
			Waypoints []struct {
				Distance float64 `json:"distance"`
			} `json:"waypoints"`
			Routes []struct {
				Geometry struct {
					Coordinates [][]json.Number `json:"coordinates"`
				} `json:"geometry"`
			} `json:"routes"`
		}
		if _, err := s.ask(ctx, strings.TrimSuffix(server, "/")+path+"?overview=full&geometries=geojson", nil, &found); err != nil {
			return road{}, err
		}
		if found.Code != "Ok" || len(found.Routes) == 0 {
			return road{}, errNoRoute
		}
		way, err := wayOf(found.Routes[0].Geometry.Coordinates)
		if err != nil {
			return road{}, s.silent(ctx, err)
		}
		answer := road{route: MapRoute{Points: way, Meters: geography.Length(way), Credit: routesCredit}}
		for _, point := range found.Waypoints {
			answer.metersAway = append(answer.metersAway, point.Distance)
		}
		return answer, nil
	})
}

func coordinate(degrees float64) string {
	return strconv.FormatFloat(degrees, 'f', coordinateScale, 64)
}

func wayOf(coordinates [][]json.Number) ([]core.GeoPoint, error) {
	way := make([]core.GeoPoint, 0, len(coordinates))
	for _, pair := range coordinates {
		if len(pair) < 2 {
			return nil, errStatus
		}
		longitude, longitudeErr := pair[0].Float64()
		latitude, latitudeErr := pair[1].Float64()
		point := core.GeoPoint{Latitude: latitude, Longitude: longitude}
		if longitudeErr != nil || latitudeErr != nil || !isOnEarth(point) {
			return nil, errStatus
		}
		if len(way) == 0 || way[len(way)-1] != point {
			way = append(way, point)
		}
	}
	if len(way) == 0 {
		return nil, fmt.Errorf("%w: a route without points", errStatus)
	}
	for tolerance := firstTolerance; len(way) > longestRoute; tolerance *= 2 {
		way = simpler(way, tolerance)
	}
	return way, nil
}

func (s *Service) FindPlace(ctx context.Context, words string) (core.FoundPlace, error) {
	found, err := s.searchPlaces(ctx, words)
	if err != nil {
		return core.FoundPlace{}, err
	}
	if len(found.Items) == 0 {
		return core.FoundPlace{}, core.ErrNotFound
	}
	return core.FoundPlace(found.Items[0]), nil
}

func (s *Service) FollowRoads(ctx context.Context, points []core.GeoPoint, by string) (core.RoadWay, error) {
	found, err := s.followRoads(ctx, points, by)
	return core.RoadWay{Points: found.route.Points, MetersAway: found.metersAway}, err
}
