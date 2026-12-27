package push

import (
	"context"
	"slices"
)

func (c *courier) phonesAtRest(ctx context.Context, outgoing message, targets []target) []string {
	if outgoing.Urgent || outgoing.Quiet || c.devices == nil {
		return nil
	}
	inUse := c.devices.PhonesInUse()
	isInUse := func(deviceID string) bool { return slices.Contains(inUse, deviceID) }
	isShownThere := false
	var resting []string
	for _, to := range targets {
		switch {
		case to.deviceID == "":
		case isInUse(to.deviceID):
			isShownThere = true
		default:
			resting = append(resting, to.deviceID)
		}
	}
	if len(resting) == 0 || !isShownThere && !slices.ContainsFunc(outgoing.AlreadyShownOn, isInUse) {
		return nil
	}
	settings, err := c.settings.Current(ctx)
	if err != nil {
		c.logger.Warn("a message rings on every phone although one is in use", "key", outgoing.Key, "error", err)
		return nil
	}
	if !settings.RingsOnPhoneInUse {
		return nil
	}
	return resting
}
