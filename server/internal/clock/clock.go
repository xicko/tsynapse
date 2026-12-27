package clock

import "time"

func Now() time.Time { return time.Now().Round(0) }

func Since(earlier time.Time) time.Duration { return max(0, Now().Sub(earlier)) }

func Until(later time.Time) time.Duration { return later.Sub(Now()) }

func AwakeSince(started time.Time) time.Duration { return time.Since(started) }

func AwakeUntil(due time.Time) time.Duration { return time.Until(due) }

func Later(one, other time.Time) time.Time {
	if one.After(other) {
		return one
	}
	return other
}

func Known(at time.Time) *time.Time {
	if at.IsZero() {
		return nil
	}
	return &at
}
