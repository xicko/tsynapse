//go:build unix

package adb

import (
	"slices"
	"strings"
	"testing"
)

func TestTheHubAllowsMockLocationsForItsOwnAppOnly(t *testing.T) {
	t.Parallel()
	served := servePhone(t, "")
	if err := served.service.AllowMockLocation(t.Context(), phone.ID); err != nil {
		t.Fatal(err)
	}
	if calls := served.phone.Calls(); !slices.ContainsFunc(calls, func(call string) bool {
		return strings.HasSuffix(call, "shell appops set com.xicko.tsynapse android:mock_location allow")
	}) {
		t.Errorf("the phone got %q", calls)
	}
	if err := served.service.AllowMockLocation(t.Context(), "nowhere"); err == nil {
		t.Error("a phone that does not exist allows it")
	}
}
