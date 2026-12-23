package backup

import (
	"strings"
	"testing"
	"time"
)

func TestEveryFileIsCheckedOnceAWeek(t *testing.T) {
	t.Parallel()
	start := time.Date(2026, 12, 22, 4, 0, 0, 0, time.UTC)
	for _, name := range []string{"a", "tsynapse-2026-12-22T093000Z.tar", strings.Repeat("0f", 32)} {
		days := 0
		for day := range 7 {
			if IsDueThisWeek(name, start.AddDate(0, 0, day)) {
				days++
			}
		}
		if days != 1 {
			t.Errorf("%s is checked on %d days of a week", name, days)
		}
	}
}
