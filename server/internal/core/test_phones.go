package core

import (
	"context"
	"encoding/json"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type PhoneAsk struct {
	SessionID uuid.UUID
	Tool      string
	Arguments json.RawMessage
}

type PhoneAnswer struct {
	Text    string
	Shown   string
	Picture []byte
}

type TestPhones interface {
	AreAny(ctx context.Context) (bool, error)
	Use(ctx context.Context, asked PhoneAsk) (PhoneAnswer, error)
}

type HeldPhones interface {
	Holds(ctx context.Context, sessionID uuid.UUID, deviceID string) (bool, error)
}

type PhoneTouch struct {
	Kind         string
	Key          string
	Text         string
	X            int
	Y            int
	ToX          int
	ToY          int
	Milliseconds int
}

type PhoneBuild struct {
	SizeBytes int64
	Content   io.ReadCloser
}

type PhoneFile struct {
	Path string
	Open func(ctx context.Context) (PhoneBuild, error)
}

type PhoneHands interface {
	WakeForAgent(ctx context.Context, deviceID string) error
	LookForAgent(ctx context.Context, deviceID string) (nodelink.ADBLook, error)
	TouchForAgent(ctx context.Context, deviceID string, touches ...PhoneTouch) error
	OpenForAgent(ctx context.Context, deviceID, app string) error
	InstallForAgent(ctx context.Context, deviceID string, file PhoneFile) (note string, err error)
	PickForAgent(ctx context.Context, deviceID, file string) error
	PermitForAgent(ctx context.Context, deviceID string, allows bool) error
	LogForAgent(ctx context.Context, deviceID, app string, lines int) (string, error)
}

type PhoneUser struct {
	SessionID uuid.UUID
	NodeID    string
	Title     string
	IsActive  bool
	SpokenAt  time.Time
	Simulates bool
}

type PhoneUsers interface {
	PhoneUser(ctx context.Context, sessionID uuid.UUID) (PhoneUser, error)
	OpenBuild(ctx context.Context, sessionID uuid.UUID, file string) (PhoneBuild, error)
	SimulatedPhone(sessionID, useID uuid.UUID) PhoneHands
	EndSimulated(ctx context.Context, useID uuid.UUID, nodeID string)
	PhonesChanged()
}

type MarkedPhones interface {
	IsTestPhone(ctx context.Context, deviceID string) (bool, error)
}

type CarriedPhone interface {
	CarriedPhone(ctx context.Context) (deviceID string, err error)
}

type AndroidApps interface {
	AndroidApp() (version string, versionCode int64)
}

type Givers interface {
	WhyNotGiver(ctx context.Context, caller identity.Caller) (string, error)
}
