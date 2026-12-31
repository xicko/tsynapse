package core

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	AgentsAsk   = "ask"
	AgentsAllow = "allow"
	AgentsNever = "never"
)

type DeviceAsk struct {
	SessionID uuid.UUID
	NodeID    string
	Tool      string
	Arguments json.RawMessage
	Approved  *nodelink.AgentCrewQuestion
	Asker     identity.Caller
}

type DeviceAnswer struct {
	Text      string
	Shown     string
	Question  *nodelink.AgentCrewQuestion
	Recipient *nodelink.AgentRecipient
}

type DeviceTools interface {
	Use(ctx context.Context, asked DeviceAsk) (DeviceAnswer, error)
}

type DeviceHands interface {
	Wakeable(ctx context.Context, deviceID string) error
	WakeForAgent(ctx context.Context, deviceID string) error
}

type Computers interface {
	UsedFor(ctx context.Context, capability nodelink.Capability) ([]string, error)
}
