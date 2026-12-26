package devices

import (
	"slices"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/devices/store"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestRulesHearWhenADeviceGoesOnOrOff(t *testing.T) {
	t.Parallel()
	const on, off = core.MomentDeviceOn, core.MomentDeviceOff
	for name, test := range map[string]struct {
		online []bool
		asked  nodelink.PowerAction
		want   []core.MomentKind
	}{
		"the first look":             {online: []bool{false, false, true}},
		"off and on again":           {online: []bool{true, false, false, true, true}, want: []core.MomentKind{off, on}},
		"a short loss":               {online: []bool{true, false, true, false, true}},
		"turned off by the owner":    {online: []bool{true, false, false, true, true}, asked: nodelink.PowerShutDown, want: []core.MomentKind{off, on}},
		"a restart is not going off": {online: []bool{true, false, false, true, true}, asked: nodelink.PowerRestart},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var tracker presence
			var power powerChanges
			now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
			if test.asked != "" {
				power.begin(phoneID, nodelink.PowerChange{Action: test.asked}, now)
			}
			var heard []core.MomentKind
			for _, online := range test.online {
				before := tracker.sightings
				observed := []store.Device{{ID: phoneID, Online: online}}
				tracker.next(observed, &power, now)
				for _, moment := range onAndOff(before, tracker.sightings, observed) {
					heard = append(heard, moment.Kind)
				}
			}
			if !slices.Equal(heard, test.want) {
				t.Fatalf("heard %q, want %q", heard, test.want)
			}
		})
	}
}

func (t *town) wantHeard(heard *[]core.Moment, want ...core.MomentKind) {
	t.t.Helper()
	var got []core.MomentKind
	for _, moment := range *heard {
		if moment.DeviceID == phoneID && (moment.Kind == core.MomentHome || moment.Kind == core.MomentAway) {
			got = append(got, moment.Kind)
		}
	}
	*heard = nil
	if !slices.Equal(got, want) {
		t.t.Fatalf("heard %q, want %q", got, want)
	}
}

func TestRulesHearWhenAPhoneLeavesAndComesHome(t *testing.T) {
	t.Parallel()
	town := newTown(t, phone())
	var heard []core.Moment
	listen := func() { town.service.TellMoments(func(moment core.Moment) { heard = append(heard, moment) }) }
	listen()
	town.atHome()
	town.wantHeard(&heard)

	town.leaveHome()
	town.look()
	town.wantHeard(&heard)
	town.lookFor(awayAfter + placeInterval)
	town.wantHeard(&heard, core.MomentAway)

	town.start()
	listen()
	town.look()
	town.wantHeard(&heard)
	town.comeHome()
	town.look()
	town.look()
	town.wantHeard(&heard, core.MomentHome)

	town.turnOff(phoneID)
	town.lookFor(unknownAfter + placeInterval)
	town.wantState(stateUnknown)
	town.turnOn(phoneID)
	town.look()
	town.wantState(stateHome)
	town.wantHeard(&heard)
}
