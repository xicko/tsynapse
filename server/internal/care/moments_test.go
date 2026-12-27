package care

import (
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core"
)

func TestAProblemStartsARuleWhenItBegins(t *testing.T) {
	t.Parallel()
	bench := newBench(t)
	var told []core.Moment
	bench.service.TellMoments(func(moment core.Moment) { told = append(told, moment) })
	bench.muteDisk(true)
	about := problemOf(hub, 1)
	about.DeviceID = "n1"

	bench.find("disk", about)
	bench.look(1)
	if len(told) != 0 {
		t.Fatalf("one look told %+v", told)
	}
	bench.look(3)
	about.Level = 2
	bench.find("disk", about)
	bench.look(2)
	bench.find("disk", fine(hub))
	bench.look(2)
	bench.find("disk", about)
	bench.look(2)
	if want := []core.Moment{{Kind: core.MomentProblem, DeviceID: "n1", Problem: "disk"}}; !slices.EqualFunc(told, want, isSame) {
		t.Fatalf("told %+v, want %+v", told, want)
	}
	if labels := bench.service.Labels(); labels["disk"].String() != "The disk is full" {
		t.Errorf("the labels are %v", labels)
	}
}

func isSame(one, other core.Moment) bool {
	return one.Kind == other.Kind && one.DeviceID == other.DeviceID && one.Problem == other.Problem
}
