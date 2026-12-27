package comeback

import (
	"slices"
	"testing"
)

func TestOnlyWhatRunsAndIsNotOfTheSystemIsAService(t *testing.T) {
	t.Parallel()
	const listed = "PID\tStatus\tLabel\n" +
		"512\t0\tcom.apple.Finder\n" +
		"-\t0\tcom.example.updater\n" +
		"881\t0\thomebrew.mxcl.database\n" +
		"900\t0\tapplication.com.example.browser.123.456\n" +
		"77\t0\tcom.xicko.tsynapse.node\n"
	found := servicesIn(listed)
	if !slices.EqualFunc(found, []string{"homebrew.mxcl.database"}, func(one Thing, name string) bool { return one.Kind == Service && one.Name == name }) {
		t.Errorf("found %+v", found)
	}
}
