package throttle

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
)

type moodySystem struct {
	refuses error
	asked   []int
}

func (m *moodySystem) isApproximate() bool { return false }

func (m *moodySystem) enter(context.Context, string, string, int) (seat, error) {
	return nil, errors.New("nobody enters here")
}

func (m *moodySystem) limit(_ context.Context, percent int) error {
	m.asked = append(m.asked, percent)
	return m.refuses
}

func TestALimitThatTheSystemRefusedIsAskedForAgain(t *testing.T) {
	t.Parallel()
	system := &moodySystem{}
	var log bytes.Buffer
	limited := with(slog.New(slog.NewTextHandler(&log, nil)), func() (first, spare way) { return system, nil })
	system.refuses = errors.New("systemd starts anew")
	limited.Set(t.Context(), 40)
	limited.TryAgain(t.Context())
	if limited.Problem() == nil || strings.Count(log.String(), "systemd starts anew") != 1 {
		t.Fatalf("the refusal is %v, and the log says:\n%s", limited.Problem(), log.String())
	}
	system.refuses = nil
	limited.TryAgain(t.Context())
	limited.TryAgain(t.Context())
	if want := []int{Unlimited, 40, 40, 40}; limited.Problem() != nil || !slices.Equal(system.asked, want) {
		t.Fatalf("the system was asked for %v, want %v: %v", system.asked, want, limited.Problem())
	}
}
