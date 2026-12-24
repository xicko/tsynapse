package nodelink

type PowerAction string

const (
	PowerSleep    PowerAction = "sleep"
	PowerShutDown PowerAction = "shut-down"
	PowerRestart  PowerAction = "restart"
	PowerLock     PowerAction = "lock"
)

var PowerActions = []PowerAction{PowerSleep, PowerShutDown, PowerRestart, PowerLock}

func (a PowerAction) EndsPrograms() bool {
	return a == PowerShutDown || a == PowerRestart
}

type PowerOffer struct {
	Actions []PowerAction  `json:"actions"`
	Missing []MissingPower `json:"missing,omitempty"`
	Forces  bool           `json:"forces,omitempty"`
}

type MissingPower struct {
	Action PowerAction `json:"action"`
	Reason string      `json:"reason"`
}

type PowerChange struct {
	Action PowerAction `json:"action"`
	Force  bool        `json:"force,omitempty"`
}

type PowerFailed struct {
	Action  PowerAction `json:"action"`
	Reason  string      `json:"reason"`
	Blocked bool        `json:"blocked,omitempty"`
}
