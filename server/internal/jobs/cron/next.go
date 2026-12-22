package cron

import "time"

type period struct {
	start          time.Time
	end            time.Time
	offset         time.Duration
	previousOffset time.Duration
}

func periodAt(moment time.Time) period {
	start, end := moment.ZoneBounds()
	current := period{start: start, end: end, offset: offsetOf(moment)}
	current.previousOffset = current.offset
	if !start.IsZero() {
		current.previousOffset = offsetOf(start.Add(-time.Nanosecond))
	}
	return current
}

func (p period) contains(moment time.Time) bool {
	return p.end.IsZero() || moment.Before(p.end)
}

func (s Schedule) Next(after time.Time, location *time.Location) time.Time {
	after = after.Round(0).In(location)
	current := periodAt(after)
	from := wallAt(after, current.offset).Truncate(time.Minute).Add(time.Minute)
	if !s.everyHour && !current.start.IsZero() {
		if repeatedUntil := wallAt(current.start, current.previousOffset); from.Before(repeatedUntil) {
			from = repeatedUntil
		}
	}
	for wall := s.nextWall(from); !wall.IsZero(); {
		moment := wall.Add(-current.offset).In(location)
		if moment.Before(current.start) {
			return current.start
		}
		if current.contains(moment) {
			return moment
		}
		current = periodAt(current.end)
		if s.everyHour {
			wall = s.nextWall(wallAt(current.start, current.offset))
		}
	}
	return time.Time{}
}

func offsetOf(moment time.Time) time.Duration {
	_, seconds := moment.Zone()
	return time.Duration(seconds) * time.Second
}

func wallAt(moment time.Time, offset time.Duration) time.Time {
	return moment.UTC().Add(offset)
}
