package nodelink

import "log/slog"

const (
	MethodLookout     = "node.lookout"
	MethodLookoutTold = "node.lookoutTold"
	MethodHubLeaves   = "node.hubLeaves"

	hidden = "hidden"
)

type Secret string

func (Secret) String() string { return hidden }

func (Secret) GoString() string { return hidden }

func (Secret) LogValue() slog.Value { return slog.StringValue(hidden) }

type Lookout struct {
	Project      string         `json:"project,omitempty"`
	Access       Secret         `json:"access,omitempty"`
	LastsSeconds int64          `json:"lastsSeconds,omitempty"`
	Phones       []LookoutPhone `json:"phones,omitempty"`
}

func (Lookout) LogValue() slog.Value { return slog.StringValue(hidden) }

type LookoutPhone struct {
	DeviceID string `json:"deviceId"`
	Address  Secret `json:"address"`
}

func (LookoutPhone) LogValue() slog.Value { return slog.StringValue(hidden) }

type LookoutTold struct {
	AwaySeconds int64    `json:"awaySeconds"`
	DeviceIDs   []string `json:"deviceIds"`
}
