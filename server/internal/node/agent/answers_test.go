package agent

import (
	"context"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/clock/clocktest"
)

func TestAnAnswerFromBeforeANapIsAskedForAgain(t *testing.T) {
	t.Parallel()
	asked := 0
	kept := newAnswers(func(int, error) time.Duration { return time.Hour })
	ask := func() int {
		answer, err := kept.get(t.Context(), "how much is left", func(context.Context) (int, error) {
			asked++
			return asked, nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return answer
	}
	if first, again := ask(), ask(); first != 1 || again != 1 {
		t.Fatalf("asked twice within the hour: %d, %d", first, again)
	}
	kept.checks["how much is left"].started = clocktest.BeforeNap(8 * time.Hour)
	if later := ask(); later != 2 {
		t.Fatalf("after a nap of 8 hours the answer is still the old one: %d", later)
	}
}
