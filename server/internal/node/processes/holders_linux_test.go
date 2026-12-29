package processes

import (
	"os"
	"testing"
)

func skipInsideOfAService(t *testing.T) {
	t.Helper()
	if isInService(os.Getpid()) {
		t.Skip("NOT TESTED: a service of systemd runs these tests, and a program of a service is never named")
	}
}

func TestAProgramOfAServiceIsKnownByItsGroup(t *testing.T) {
	t.Parallel()
	for groups, want := range map[string]bool{
		"0::/system.slice/database.service\n":                                      true,
		"0::/user.slice/user-1000.slice/user@1000.service/app.slice/web.service\n": true,
		"0::/user.slice/user-1000.slice/user@1000.service\n":                       false,
		"0::/user.slice/user-1000.slice/session-2.scope\n":                         false,
		"": false,
	} {
		if got := isServiceGroup(groups); got != want {
			t.Errorf("%q is a service: %v", groups, got)
		}
	}
}
