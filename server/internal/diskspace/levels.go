package diskspace

import "fmt"

const (
	Low       = 1
	AlmostOut = 2

	gibibyte     = 1 << 30
	leastFree    = 5 * gibibyte
	mostFree     = 20 * gibibyte
	urgentFree   = 2 * gibibyte
	gigabyte     = 1e9
	roundedBelow = 10
)

func (s Space) Levels() (level, keeps int32) {
	low := min(max(s.Total/10, leastFree), mostFree, s.Total/4)
	urgent := min(urgentFree, s.Total/10)
	switch {
	case s.Free < urgent:
		level = AlmostOut
	case s.Free < low:
		level = Low
	}
	switch {
	case s.Free < urgent+urgent/2:
		keeps = AlmostOut
	case s.Free < low+low/5:
		keeps = Low
	}
	return level, keeps
}

func InGigabytes(bytes int64) string {
	amount := float64(bytes) / gigabyte
	if amount < roundedBelow {
		return fmt.Sprintf("%.1f GB", amount)
	}
	return fmt.Sprintf("%.0f GB", amount)
}
