package maps

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	tag       = "maps"
	tilesPath = "/map/tiles/"
)

type MapCredit struct {
	Text string `json:"text"`
	URL  string `json:"url" format:"uri"`
}

type MapRoute struct {
	Points []core.GeoPoint `json:"points" nullable:"false" doc:"At most 2000 points that follow roads"`
	Meters float64         `json:"meters" doc:"The length of the route"`
	Credit []MapCredit     `json:"credit" nullable:"false" doc:"Whom to name beside the route"`
}

type RouteInput struct {
	Body struct {
		Points []core.GeoPoint `json:"points" minItems:"2" maxItems:"50" nullable:"false" doc:"The places that the route leads through, in this order"`
		By     string          `json:"by" enum:"foot,bike,car"`
	}
}

type MapPlace struct {
	Name string `json:"name" doc:"The full name with its street, town and country"`
	core.GeoPoint
}

type MapPlaceList struct {
	Items  []MapPlace  `json:"items" nullable:"false" doc:"At most 5, the best one first"`
	Credit []MapCredit `json:"credit" nullable:"false" doc:"Whom to name beside the places"`
}

type PlacesInput struct {
	Words string `query:"words" required:"true" minLength:"2" maxLength:"200" doc:"The name or the address of a place"`
}

func (s *Service) Register(api huma.API, sockets chi.Router) {
	route := core.Operation("find-map-route", http.MethodPost, "/map/route", tag, "Find a route that follows roads", http.StatusOK)
	route.Description = "The hub asks the servers of FOSSGIS, at most once a second. They see the points and the address of the hub, so an app asks only when a person wants to follow roads."
	places := core.Operation("find-map-places", http.MethodGet, "/map/places", tag, "Find a place by its name", http.StatusOK)
	places.Description = "The hub asks Nominatim, at most once a second. An app asks when a person submits the words, never while they type."
	huma.Register(api, route, s.route)
	huma.Register(api, places, s.places)
	sockets.Get(tilesPath+"*", s.serveTiles)
}

func (s *Service) route(context.Context, *RouteInput) (*core.Output[MapRoute], error) {
	return nil, errComes
}

func (s *Service) places(context.Context, *PlacesInput) (*core.Output[MapPlaceList], error) {
	return nil, errComes
}
