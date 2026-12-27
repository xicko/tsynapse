package actions

import (
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	comingFor  = core.WakePatience + time.Minute
	workingFor = 24 * time.Hour
)

func comesOn(deviceID string) []core.Effect {
	return []core.Effect{{Moment: core.Moment{Kind: core.MomentDeviceOn, DeviceID: deviceID}, For: comingFor}}
}

func isShown(title wording.Text, body string) []core.Effect {
	return core.EchoesOf(title, wording.AsIs(body), messageUsefulFor)
}

func worksOn(jobID, computerID string) []core.Effect {
	var effects []core.Effect
	for _, kind := range []core.MomentKind{core.MomentJobDone, core.MomentJobFailed} {
		effects = append(effects, core.Effect{Moment: core.Moment{Kind: kind, JobID: jobID}, For: workingFor, JobID: jobID})
	}
	if computerID == "" {
		return effects
	}
	for _, kind := range []core.MomentKind{core.MomentDeviceOn, core.MomentDeviceOff} {
		effects = append(effects, core.Effect{Moment: core.Moment{Kind: kind, DeviceID: computerID}, For: workingFor, JobID: jobID, Afterwards: comingFor})
	}
	return effects
}
