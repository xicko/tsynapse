package core

import (
	"context"
	"time"

	"github.com/google/uuid"
)

const AndroidPackage = "com.xicko.tsynapse"

type MockLocationWish struct {
	SessionID       uuid.UUID
	Points          []GeoPoint
	MetersPerSecond float64
	Repeat          string
	Lasts           time.Duration
	WhileHeld       bool
	Replaces        int64
}

type MockLocationChange struct {
	MetersPerSecond *float64
	IsPaused        *bool
	Lasts           *time.Duration
}

type ReplacedMockLocation struct {
	Revision int64
	Starter  string
}

type StartedMockLocation struct {
	EndsAt  time.Time
	Problem string
}

type MockLocations interface {
	CanStart(ctx context.Context, sessionID uuid.UUID, deviceID string) (ReplacedMockLocation, error)
	StartForAgent(ctx context.Context, deviceID string, wish MockLocationWish) (StartedMockLocation, error)
	ChangeForAgent(ctx context.Context, sessionID uuid.UUID, deviceID string, change MockLocationChange) error
	StopForAgent(ctx context.Context, sessionID uuid.UUID, deviceID string) error
}

type MockLocationAllower interface {
	AllowMockLocation(ctx context.Context, deviceID string) error
}

type AppsReached interface {
	ReachesApp(ctx context.Context, deviceID string) (bool, error)
}

type FoundPlace struct {
	Name string
	GeoPoint
}

type RoadWay struct {
	Points     []GeoPoint
	MetersAway []float64
}

type Maps interface {
	FindPlace(ctx context.Context, words string) (FoundPlace, error)
	FollowRoads(ctx context.Context, points []GeoPoint, by string) (RoadWay, error)
}
