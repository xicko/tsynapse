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

	mostStops       = 500
	mostRoadStops   = 50
	mostPlaces      = 10
	mostStopsShown  = 10
	longestPlace    = 200
	usualMinutes    = 15
	longestMinutes  = 60
	slowest         = 0.36
	fastest         = 1080.0
	kmhPerMeters    = 3.6
	stopsOnce       = "once"
	namesTheMap     = " Map data: © OpenStreetMap contributors."
	timeOfDayLayout = "15:04 MST"

	errNoStops    = core.AgentRefusalError("Name 1 to 500 stops, each with a place, or with a latitude and a longitude.")
	errManyPlaces = core.AgentRefusalError("At most 10 stops can have the name of a place. Give the others with latitude and longitude.")
	errRoads      = core.AgentRefusalError("follow_roads is foot, bike or car, and needs 2 to 50 stops.")
	errSpeed      = core.AgentRefusalError("speed_kmh is from 0.36 to 1080.")
	errRepeat     = core.AgentRefusalError("repeat is once, loop or back-and-forth.")
	errMinutes    = core.AgentRefusalError("minutes is from 1 to 60.")
	errMockChange = core.AgentRefusalError("Give speed_kmh, or do with pause, resume or stop.")
)

var (
	usualSpeeds = map[string]float64{"": 5, "foot": 5, "bike": 15, "car": 50}
	repeats     = []string{stopsOnce, "loop", "back-and-forth"}

	whyNoMock = map[string]string{
		"not-allowed":  "The phone does not let tsynapse set its location. The owner can choose tsynapse in the developer options of the phone, under the app for mock locations.",
		"location-off": "Location is turned off on the phone. The owner can turn it on there.",
		"no-answer":    "The phone did not answer in time, and does not begin later. It may be off or without a connection.",
	}
)

type way struct {
	points  []core.GeoPoint
	stops   []string
	meters  float64
	isFound bool
}

func (s *Service) mock(ctx context.Context, asked core.DeviceAsk, wanted nodelink.DeviceMockAsk) (core.DeviceAnswer, error) {
	if err := settleMock(&wanted); err != nil {
		return core.DeviceAnswer{}, err
	}
	device, err := s.named(ctx, wanted.Device)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	if err := s.movers.Locations.CanStart(ctx, device.ID); err != nil {
		return core.DeviceAnswer{}, err
	}
	way, err := s.wayThrough(ctx, wanted)
	if err != nil {
		return core.DeviceAnswer{}, err
	}
	question := nodelink.AgentCrewQuestion{Title: mockTitle, Text: strings.Join(append(describeMock(way, wanted), "device: "+titled(device)), "\n")}
	if !isApproved(asked, question) {
		isHeld, err := s.movers.Held.Holds(ctx, asked.SessionID, device.ID)
		if err != nil {
			return core.DeviceAnswer{}, err
		}
		if !isHeld {
			return core.DeviceAnswer{Question: &question}, nil
		}
	}
	started, err := s.movers.Locations.StartForAgent(ctx, device.ID, core.MockLocationWish{
		SessionID: asked.SessionID, Points: way.points, MetersPerSecond: wanted.SpeedKmh / kmhPerMeters, Repeat: wanted.Repeat,
		Lasts: time.Duration(wanted.Minutes) * time.Minute,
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
	case !isKnown || wanted.FollowRoads != "" && (len(wanted.Stops) < 2 || len(wanted.Stops) > mostRoadStops):
		return errRoads
	case wanted.SpeedKmh < slowest || wanted.SpeedKmh > fastest:
		return errSpeed
	case !slices.Contains(repeats, wanted.Repeat):
		return errRepeat
	case wanted.Minutes < 0 || wanted.Minutes > longestMinutes:
		return errMinutes
	}
	places := 0
	for _, stop := range wanted.Stops {
		hasPoint := stop.Latitude != nil && stop.Longitude != nil && math.Abs(*stop.Latitude) <= 90 && math.Abs(*stop.Longitude) <= 180
		switch {
		case stop.Place == "" && hasPoint:
		case stop.Place != "" && stop.Latitude == nil && stop.Longitude == nil && len(stop.Place) <= longestPlace:
			places++
		default:
			return errNoStops
		}
	}
	if places > mostPlaces {
		return errManyPlaces
	}
	return nil
}

func (s *Service) wayThrough(ctx context.Context, wanted nodelink.DeviceMockAsk) (way, error) {
	found := way{isFound: wanted.FollowRoads != ""}
	for _, stop := range wanted.Stops {
		if stop.Place == "" {
			point := core.GeoPoint{Latitude: *stop.Latitude, Longitude: *stop.Longitude}
			found.points = append(found.points, point)
			found.stops = append(found.stops, degrees(point.Latitude)+", "+degrees(point.Longitude))
			continue
		}
		place, err := s.movers.Maps.FindPlace(ctx, stop.Place)
		if errors.Is(err, core.ErrNotFound) {
			return way{}, core.AgentRefusalError(fmt.Sprintf("No place is found for %q. Write it another way, or give latitude and longitude.", stop.Place))
		}
		if err != nil {
			return way{}, err
		}
		found.isFound = true
		found.points = append(found.points, place.GeoPoint)
		found.stops = append(found.stops, plain(place.Name))
	}
	if wanted.FollowRoads != "" {
		points, err := s.movers.Maps.FollowRoads(ctx, found.points, wanted.FollowRoads)
		if err != nil {
			return way{}, err
		}
		found.points = points
	}
	found.meters = geography.Length(found.points)
	return found, nil
}

func degrees(value float64) string {
	return strconv.FormatFloat(value, 'f', 5, 64)
}

func describeMock(found way, wanted nodelink.DeviceMockAsk) []string {
	lasts := fmt.Sprintf("lasts: %d min", wanted.Minutes)
	if len(found.stops) == 1 {
		return []string{"place: " + found.stops[0], lasts}
	}
	lines := make([]string, 0, mostStopsShown+4)
	for index, stop := range found.stops {
		switch {
		case index == 0:
			lines = append(lines, "from: "+stop)
		case index == len(found.stops)-1:
			lines = append(lines, "to: "+stop)
		case len(found.stops) <= mostStopsShown || index < mostStopsShown-1:
			lines = append(lines, "over: "+stop)
		case index == mostStopsShown-1:
			lines = append(lines, fmt.Sprintf("over: %d more", len(found.stops)-mostStopsShown))
		}
	}
	return append(lines, "length: "+distance(found.meters)+roads(wanted), "speed: "+speed(wanted.SpeedKmh), "repeat: "+wanted.Repeat, lasts)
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
	told += " It ends at " + endsAt.UTC().Format(timeOfDayLayout) + ", or before with change_mock_location."
	if found.isFound {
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
