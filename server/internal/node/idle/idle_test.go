package idle

import (
	"regexp"
	"testing"
	"time"
)

func TestTheAnswerOfTheSystemIsRead(t *testing.T) {
	t.Parallel()
	number := regexp.MustCompile(`idle (\d+)`)
	if got, err := find("up 3\nidle 90000\n", number, time.Millisecond); err != nil || got != 90*time.Second {
		t.Errorf("find() = %v, %v", got, err)
	}
	for _, wrong := range []string{"", "idle soon", "idle 99999999999999999999"} {
		if got, err := find(wrong, number, time.Millisecond); err == nil {
			t.Errorf("find(%q) = %v", wrong, got)
		}
	}
}
