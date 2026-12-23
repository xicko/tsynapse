package backups

import (
	"errors"
	"time"
	_ "time/tzdata"
)

const (
	firstDelay  = 5 * time.Minute
	lookEvery   = 5 * time.Minute
	warnAfter   = 36 * time.Hour
	warnAgain   = 7 * 24 * time.Hour
	trialEvery  = 7 * 24 * time.Hour
	firstRetry  = 10 * time.Minute
	retryFactor = 3
	lastRetry   = 2 * time.Hour
)

var errUnknownZone = errors.New("this time zone is not known")

func loadZone(name string) (*time.Location, error) {
	if name == "" || name == "Local" {
		return nil, errUnknownZone
	}
	location, err := time.LoadLocation(name)
	if err != nil {
		return nil, errUnknownZone
	}
	return location, nil
}

func around(now time.Time, hour int, zone *time.Location) (previous, next time.Time) {
	local := now.In(zone)
	at := func(day int) time.Time {
		return time.Date(local.Year(), local.Month(), local.Day()+day, hour, 0, 0, 0, zone)
	}
	if today := at(0); today.After(now) {
		return at(-1).UTC(), today.UTC()
	}
	return at(0).UTC(), at(1).UTC()
}
