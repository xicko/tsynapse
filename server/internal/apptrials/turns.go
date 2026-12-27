package apptrials

import (
	"slices"
	"time"

	"github.com/xicko/tsynapse/server/internal/apptrials/store"
)

const (
	noTrial = "none"
	trying  = "trying"
	silent  = "silent"
	passed  = "passed"
	failed  = "failed"
	given   = "given"

	enoughOnScreen = 5 * time.Minute
	enoughQuiet    = 12 * time.Hour
	longestTurn    = 12 * time.Hour
	seenWithin     = 24 * time.Hour
	tooManyEnds    = 2
	lately         = time.Hour
	answersWithin  = 2 * time.Hour
)

const (
	rankForTests = iota
	rankOfOthers
	rankOfCarried
	rankWithoutTrial
)

type trial struct {
	store.AppTrial
	runs []store.AppRun
	rank func(deviceID string) int
	now  time.Time
}

func canTry(run store.AppRun) bool {
	return run.Follows && run.KnowsEnds
}

func isBroken(run store.AppRun) bool {
	return run.BadEnds >= tooManyEnds
}

func needsRepair(run store.AppRun) bool {
	return isBroken(run) && time.Duration(run.QuietSeconds)*time.Second < lately
}

func verdictOn(run store.AppRun, before string) string {
	isQuiet := time.Duration(run.OnScreenSeconds)*time.Second >= enoughOnScreen || time.Duration(run.QuietSeconds)*time.Second >= enoughQuiet
	switch {
	case before == given || !run.KnowsEnds:
		return before
	case isBroken(run):
		return failed
	case (before == trying || before == silent) && isQuiet:
		return passed
	default:
		return before
	}
}

func (t trial) runOf(deviceID string) (store.AppRun, bool) {
	index := slices.IndexFunc(t.runs, func(run store.AppRun) bool { return run.DeviceID == deviceID })
	if index < 0 {
		return store.AppRun{}, false
	}
	return t.runs[index], true
}

func (t trial) turnIsOver() bool {
	if t.DeviceID == nil || t.TurnAt == nil || t.now.Sub(*t.TurnAt) < longestTurn {
		return false
	}
	run, isSeen := t.runOf(*t.DeviceID)
	return t.Heard || !isSeen || t.now.Sub(run.ReportedAt) >= answersWithin
}

func (t trial) fellSilent() bool {
	return t.State == trying && !t.Heard && t.turnIsOver()
}

func (t trial) hadTurn(deviceID string) bool {
	return t.turnIsOver() && *t.DeviceID == deviceID
}

func (t trial) nobodyTakesItSince() time.Time {
	if t.turnIsOver() {
		return t.TurnAt.Add(longestTurn)
	}
	return t.BeganAt
}

func (t trial) holder() string {
	if t.DeviceID == nil || t.TurnAt == nil || t.turnIsOver() {
		return ""
	}
	if run, isSeen := t.runOf(*t.DeviceID); !isSeen || !run.Follows && run.VersionCode < t.VersionCode {
		return ""
	}
	return *t.DeviceID
}

func (t trial) next(except string) string {
	best, bestRank := "", rankWithoutTrial
	for _, run := range t.runs {
		if run.DeviceID == except || t.hadTurn(run.DeviceID) || run.VersionCode >= t.VersionCode || !canTry(run) {
			continue
		}
		if rank := t.rank(run.DeviceID); rank < bestRank {
			best, bestRank = run.DeviceID, rank
		}
	}
	return best
}

func (t trial) mayInstall(caller store.AppRun) bool {
	if t.State == passed || t.State == given || needsRepair(caller) {
		return true
	}
	if t.State == failed || t.State == silent {
		return false
	}
	if holder := t.holder(); holder != "" {
		return holder == caller.DeviceID
	}
	better := t.next(caller.DeviceID)
	if better == "" || t.now.Sub(t.nobodyTakesItSince()) >= longestTurn {
		return true
	}
	return canTry(caller) && !t.hadTurn(caller.DeviceID) && t.rank(caller.DeviceID) <= t.rank(better)
}

func (t trial) triedBy() string {
	if (t.State == failed || t.State == silent) && t.DeviceID != nil {
		return *t.DeviceID
	}
	if holder := t.holder(); holder != "" {
		return holder
	}
	return t.next("")
}

func (t trial) waitingFor(first string) []string {
	found := []string{}
	for _, run := range t.runs {
		if run.Follows && run.VersionCode < t.VersionCode && run.DeviceID != first {
			found = append(found, run.DeviceID)
		}
	}
	return found
}
