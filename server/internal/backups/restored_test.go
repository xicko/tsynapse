package backups

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/wording"
)

type allowing []string

func (a allowing) Allowances(context.Context) ([]wording.Text, error) {
	var allowed []wording.Text
	for _, one := range a {
		allowed = append(allowed, wording.AsIs(one))
	}
	return allowed, nil
}

func TestARestoreIsTalkedAboutUntilSomebodyLooked(t *testing.T) {
	t.Parallel()
	h := newHarness(t)
	h.service.UseAllowances(allowing{"desk may offer a shell."}, allowing{"Agents may use pixel for tests."})
	index := slices.IndexFunc(h.service.Checks(), func(check core.Check) bool { return check.Kind == restoredKind })
	check := h.service.Checks()[index]
	look := func() core.Finding {
		t.Helper()
		findings, err := check.Look(t.Context())
		if err != nil || len(findings) != 1 {
			t.Fatalf("found %+v, %v", findings, err)
		}
		return findings[0]
	}

	if found := look(); found.Level != 0 {
		t.Fatalf("a hub that was never restored says %+v", found)
	}
	h.run(t, "UPDATE backup_settings SET time_zone = 'Europe/Berlin', restored_at = now(), restored_from = $1", time.Date(2026, 12, 21, 23, 30, 0, 0, time.UTC))
	found := look()
	if found.Level == 0 || !found.Sure || !strings.HasSuffix(found.Title.String(), "22 Dec 00:30") {
		t.Fatalf("after a restore it says %+v", found)
	}
	for _, want := range []string{"desk may offer a shell.", "Agents may use pixel for tests.", "wait for a new yes"} {
		if !strings.Contains(found.Detail.String(), want) {
			t.Errorf("%q does not say %q", found.Detail, want)
		}
	}
	if err := check.Settle(t.Context()); err != nil {
		t.Fatal(err)
	}
	if found := look(); found.Level != 0 {
		t.Fatalf("after somebody looked it says %+v", found)
	}
}
