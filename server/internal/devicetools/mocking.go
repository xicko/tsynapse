package devicetools

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/geography"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mockTitle      = "Set a mock location"
	mockAction     = "agent.device.mock_location"
	mockStopAction = "agent.device.mock_location_stop"

	mostStops       = 20
	mostPlaces      = 10
	farFromTheRoad  = 500.0
	longestPlace    = 200
	usualMinutes    = 15
	longestMinutes  = 60
	slowest         = 0.36
	fastest         = 1080.0
	kmhPerMeters    = 3.6
	stopsOnce       = "once"
	namesTheMap     = " Map data: © OpenStreetMap contributors."
	timeOfDayLayout = "15:04 MST"

	errNoStops    = core.AgentRefusalError("Name 1 to 20 stops, each with a place, or with a latitude and a longitude.")
	errManyPlaces = core.AgentRefusalError("At most 10 stops can have the name of a place. Give the others with latitude and longitude.")
	errRoads      = core.AgentRefusalError("follow_roads is foot, bike or car, and needs 2 to 20 stops.")
	errSpeed      = core.AgentRefusalError("speed_kmh is from 0.36 to 1080.")
	errRepeat     = core.AgentRefusalError("repeat is once, loop or back-and-forth.")
	errMinutes    = core.AgentRefusalError("minutes is from 1 to 60.")
	errSearches   = core.AgentRefusalError("This session searched for 20 places and routes in the last hour, which is the most. Give latitude and longitude, and no follow_roads.")
	errMockChange = core.AgentRefusalError("Give speed_kmh, or do with pause, resume or stop.")
)

var (
	usualSpeeds = map[string]float64{"": 5, "foot": 5, "bike": 15, "car": 50}
	repeats     = []string{stopsOnce, "loop", "back-and-forth"}

	whyNoMock = map[string]string{
		"taken-away":   "Somebody took from tsynapse the right to set the location of this phone while it ran. The owner can choose tsynapse again in the developer options of the phone.",
		"not-allowed":  "The phone does not let tsynapse set its location. The owner can choose tsynapse in the developer options of the phone, under the app for mock locations.",
		"location-off": "Location is turned off on the phone. The owner can turn it on there.",
		"no-answer":    "The phone did not answer in time, and does not begin later. It may be off or without a connection.",
		"replaced":     "Somebody stopped or replaced the mock location before the phone began.",
	}
)

type way struct {
	points     []core.GeoPoint
	stops      []string
	metersAway []float64
	meters     float64
}

func (s *Service) mock(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceMockAsk) (core.DeviceAnswer, error) {
	if err := settleMock(&wanted); err != nil {
		return core.DeviceAnswer{}, err
	}
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	replaces, err := s.movers.Locations.CanStart(ctx, asked.SessionID, device.ID)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	question := nodelink.AgentCrewQuestion{Title: mockTitle, Text: strings.Join(describeMock(wanted, device, replaces), "\n")}
	isAllowed := isApproved(asked, question)
	if !isAllowed && replaces.Revision == 0 {
		if isAllowed, err = s.movers.Held.Holds(ctx, asked.SessionID, device.ID); err != nil {
			return core.DeviceAnswer{}, err
		}
	}
	if !isAllowed {
		if !s.searches.fit(asked.SessionID, searchesFor(wanted), s.now()) {
			return core.DeviceAnswer{}, errSearches
		}
		return core.DeviceAnswer{Question: &question}, nil
	}
	if !s.searches.take(asked.SessionID, searchesFor(wanted), s.now()) {
		return core.DeviceAnswer{}, errSearches
	}
	way, err := s.wayThrough(ctx, wanted)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	started, err := s.movers.Locations.StartForAgent(ctx, device.ID, core.MockLocationWish{
		SessionID: asked.SessionID, Points: way.points, MetersPerSecond: wanted.SpeedKmh / kmhPerMeters, Repeat: wanted.Repeat,
		Lasts: time.Duration(wanted.Minutes) * time.Minute, WhileHeld: !isApproved(asked, question), Replaces: replaces.Revision,
	})
	s.recordMock(ctx, mockAction, device.ID, err == nil && started.Problem == "")
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if started.Problem != "" {
		why, isKnown := whyNoMock[started.Problem]
		if !isKnown {
			why = "The phone could not set the mock location."
		}
		return core.DeviceAnswer{}, core.AgentRefusalError(why)
	}
	return core.DeviceAnswer{Text: toldOfMock(core.ShortName(device.Name), way, wanted, started.EndsAt)}, nil
}

func searchesFor(wanted nodelink.DeviceMockAsk) int {
	count := 0
	for _, stop := range wanted.Stops {
		if stop.Place != "" {
			count++
		}
	}
	if wanted.FollowRoads != "" {
		count++
	}
	return count
}

func settleMock(wanted *nodelink.DeviceMockAsk) error {
	usual, isKnown := usualSpeeds[wanted.FollowRoads]
	if wanted.SpeedKmh == 0 {
		wanted.SpeedKmh = usual
	}
	if wanted.Repeat == "" {
		wanted.Repeat = stopsOnce
	}
	if wanted.Minutes == 0 {
		wanted.Minutes = usualMinutes
	}
	switch {
	case len(wanted.Stops) == 0 || len(wanted.Stops) > mostStops:
		return errNoStops
	case !isKnown || wanted.FollowRoads != "" && len(wanted.Stops) < 2:
		return errRoads
	case wanted.SpeedKmh < slowest || wanted.SpeedKmh > fastest:
		return errSpeed
	case !slices.Contains(repeats, wanted.Repeat):
		return errRepeat
	case wanted.Minutes < 0 || wanted.Minutes > longestMinutes:
		return errMinutes
	}
	for _, stop := range wanted.Stops {
		hasPoint := stop.Latitude != nil && stop.Longitude != nil && math.Abs(*stop.Latitude) <= 90 && math.Abs(*stop.Longitude) <= 180
		switch {
		case stop.Place == "" && hasPoint:
		case stop.Place != "" && stop.Latitude == nil && stop.Longitude == nil && len(stop.Place) <= longestPlace && strings.TrimSpace(stop.Place) != "":
		default:
			return errNoStops
		}
	}
	if searchesFor(nodelink.DeviceMockAsk{Stops: wanted.Stops}) > mostPlaces {
		return errManyPlaces
	}
	return nil
}

func (s *Service) wayThrough(ctx context.Context, wanted nodelink.DeviceMockAsk) (way, error) {
	var found way
	for _, stop := range wanted.Stops {
		if stop.Place == "" {
			point := core.GeoPoint{Latitude: *stop.Latitude, Longitude: *stop.Longitude}
			found.points = append(found.points, point)
			found.stops = append(found.stops, nameOfStop(stop))
			continue
		}
		place, err := s.movers.Maps.FindPlace(ctx, stop.Place)
		if errors.Is(err, core.ErrNotFound) {
			return way{}, core.AgentRefusalError(fmt.Sprintf("No place is found for %q. Write it another way, or give latitude and longitude.", stop.Place))
		}
		if err != nil {
			return way{}, err
		}
		found.points = append(found.points, place.GeoPoint)
		found.stops = append(found.stops, plain(place.Name))
	}
	if wanted.FollowRoads != "" {
		road, err := s.movers.Maps.FollowRoads(ctx, found.points, wanted.FollowRoads)
		if err != nil {
			return way{}, err
		}
		found.points, found.metersAway = road.Points, road.MetersAway
	}
	found.meters = geography.Length(found.points)
	return found, nil
}

func degrees(value float64) string {
	return strconv.FormatFloat(value, 'f', 5, 64)
}

func nameOfStop(stop nodelink.MockStop) string {
	if stop.Place != "" {
		return plain(stop.Place)
	}
	return degrees(*stop.Latitude) + ", " + degrees(*stop.Longitude)
}

func describeMock(wanted nodelink.DeviceMockAsk, device core.Device, replaces core.ReplacedMockLocation) []string {
	lines := []string{"device: " + titled(device)}
	last := len(wanted.Stops) - 1
	for index, stop := range wanted.Stops {
		role := "over: "
		switch {
		case last == 0:
			role = "place: "
		case index == 0:
			role = "from: "
		case index == last:
			role = "to: "
		}
		lines = append(lines, role+nameOfStop(stop))
	}
	if last > 0 {
		way := "straight lines"
		if wanted.FollowRoads != "" {
			way = "roads (" + wanted.FollowRoads + ")"
		}
		lines = append(lines, "way: "+way, "speed: "+speed(wanted.SpeedKmh), "repeat: "+wanted.Repeat)
	}
	lines = append(lines, fmt.Sprintf("lasts: %d min", wanted.Minutes))
	if replaces.Revision != 0 {
		lines = append(lines, fmt.Sprintf("replaces: the mock location of %s, number %d", plain(replaces.Starter), replaces.Revision))
	}
	return append(lines, "afterwards: tsynapse stays the app for mock locations on this phone")
}

func roads(wanted nodelink.DeviceMockAsk) string {
	if wanted.FollowRoads == "" {
		return ""
	}
	return " along roads (" + wanted.FollowRoads + ")"
}

func toldOfMock(phone string, found way, wanted nodelink.DeviceMockAsk, endsAt time.Time) string {
	told := phone + " is now at " + found.stops[0] + ", as a mock location."
	if last := len(found.stops) - 1; last > 0 {
		once := time.Duration(found.meters / (wanted.SpeedKmh / kmhPerMeters) * float64(time.Second))
		told = fmt.Sprintf("%s now moves from %s to %s, as a mock location. The way is %s%s and takes %s once.",
			phone, found.stops[0], found.stops[last], distance(found.meters), roads(wanted), max(once, time.Second).Round(time.Second))
	}
	for index, meters := range found.metersAway {
		if meters > farFromTheRoad && index < len(found.stops) {
			told += fmt.Sprintf(" The nearest road is %s away from %s.", distance(meters), found.stops[index])
		}
	}
	told += " It ends at " + endsAt.UTC().Format(timeOfDayLayout) + ", or before with change_mock_location."
	if searchesFor(wanted) > 0 {
		told += namesTheMap
	}
	return told
}

func distance(meters float64) string {
	if meters < 1000 {
		return strconv.Itoa(int(math.Round(meters))) + " m"
	}
	return strconv.FormatFloat(meters/1000, 'f', 1, 64) + " km"
}

func speed(kmh float64) string {
	return strconv.FormatFloat(kmh, 'f', -1, 64) + " km/h"
}

func (s *Service) changeMock(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceMockChangeAsk) (core.DeviceAnswer, error) {
	change := core.MockLocationChange{}
	switch wanted.Do {
	case "pause", "resume":
		change.IsPaused = new(wanted.Do == "pause")
	case "stop", "":
	default:
		return core.DeviceAnswer{}, errMockChange
	}
	if wanted.SpeedKmh != 0 {
		if wanted.SpeedKmh < slowest || wanted.SpeedKmh > fastest {
			return core.DeviceAnswer{}, errSpeed
		}
		change.MetersPerSecond = new(wanted.SpeedKmh / kmhPerMeters)
	}
	if wanted.Do == "" && wanted.SpeedKmh == 0 {
		return core.DeviceAnswer{}, errMockChange
	}
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	name := core.ShortName(device.Name)
	if wanted.Do == "stop" {
		err := s.movers.Locations.StopForAgent(ctx, asked.SessionID, device.ID)
		s.recordMock(ctx, mockStopAction, device.ID, err == nil)
		return core.DeviceAnswer{Text: "The mock location of " + name + " is stopped."}, err
	}
	if err := s.movers.Locations.ChangeForAgent(ctx, asked.SessionID, device.ID, change); err != nil {
		return core.DeviceAnswer{}, err
	}
	return core.DeviceAnswer{Text: "The mock location of " + name + " is changed. The phone follows in a moment."}, nil
}

func (s *Service) recordMock(ctx context.Context, action, deviceID string, isDone bool) {
	outcome := core.Succeeded
	if !isDone {
		outcome = core.Failed
	}
	if err := s.audit.Record(context.WithoutCancel(ctx), action, deviceID, outcome); err != nil {
		s.logger.Error("record a mock location of an agent", "device", deviceID, "error", err)
	}
}
