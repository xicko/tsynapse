package diskspace

import (
	"fmt"
	"math"
	"time"

	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	Low       = 1
	AlmostOut = 2

	gibibyte     = 1 << 30
	leastFree    = 5 * gibibyte
	mostFree     = 20 * gibibyte
	urgentFree   = 2 * gibibyte
	gigabyte     = 1e9
	roundedBelow = 10
	roughStep    = 5

	fullSoon        = 24 * time.Hour
	stillFullSoon   = 36 * time.Hour
	fullAtOnce      = 2 * time.Hour
	stillFullAtOnce = 4 * time.Hour
)

type Outlook struct {
	Space

	FullIn time.Duration
}

func (o Outlook) Levels() (level, keeps int32) {
	level, keeps = o.levels()
	switch {
	case o.FullIn <= 0:
		return level, keeps
	case o.FullIn <= fullAtOnce:
		level = AlmostOut
	case o.FullIn <= fullSoon:
		level = max(level, Low)
	}
	switch {
	case o.FullIn <= stillFullAtOnce:
		keeps = AlmostOut
	case o.FullIn <= stillFullSoon:
		keeps = max(keeps, Low)
	}
	return level, keeps
}

func (s Space) levels() (level, keeps int32) {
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

func (o Outlook) FillsUp() bool {
	level, _ := o.levels()
	return level == 0 && o.FullIn > 0
}

func (o Outlook) Soon() wording.Text {
	switch hours := int(roughly(o.FullIn.Hours())); hours {
	case 0:
		return wording.Say("in less than an hour")
	case 1:
		return wording.Say("in about an hour")
	default:
		return wording.Say("in about %d hours", hours)
	}
}

func (o Outlook) Pace() wording.Text {
	if o.FullIn <= 0 {
		return wording.Text{}
	}
	return wording.Say("It loses about %s an hour, and %s are left.", aboutGigabytes(float64(o.Free)/o.FullIn.Hours()), InGigabytes(o.Free))
}

func aboutGigabytes(bytes float64) string {
	amount := bytes / gigabyte
	if amount < 1 {
		return fmt.Sprintf("%.1f GB", amount)
	}
	return fmt.Sprintf("%.0f GB", roughly(amount))
}

func roughly(value float64) float64 {
	if value < roundedBelow {
		return math.Round(value)
	}
	return math.Round(value/roughStep) * roughStep
}

func InGigabytes(bytes int64) string {
	amount := float64(bytes) / gigabyte
	if amount < roundedBelow {
		return fmt.Sprintf("%.1f GB", amount)
	}
	return fmt.Sprintf("%.0f GB", amount)
}
