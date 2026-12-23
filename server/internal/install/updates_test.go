package install

import (
	"os"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

func TestInstallingByHandEndsAnUpdate(t *testing.T) {
	for _, system := range everySystem {
		t.Run(system, func(t *testing.T) {
			laptop := newMachine(t, system)
			laptop.mustInstall(t, ourHub)
			place := laptop.Place()
			of := []string{place.Next(), place.Previous(), place.Part("0123"), laptop.updateRecord()}
			for _, path := range of {
				if err := os.WriteFile(path, nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			laptop.download(t, "the second version")
			laptop.mustInstall(t, ourHub)
			for _, path := range of {
				if _, err := os.Stat(path); !os.IsNotExist(err) {
					t.Errorf("%s is still there: %v", path, err)
				}
			}
		})
	}
}

func TestOnlyTheInstallationNamesTheKeyOfTheReleases(t *testing.T) {
	first, second := releasetest.NewKey(t).Public, releasetest.NewKey(t).Public
	for name, test := range map[string]struct {
		next Options
		want string
		told string
	}{
		"other settings":           {Options{StayAwake: "false"}, first, ""},
		"the same hub, no key":     {Options{Hub: hubAddress, HubDevice: hubDevice}, first, ""},
		"the same hub, a new key":  {Options{Hub: hubAddress, HubDevice: hubDevice, ReleaseKey: second}, second, "trusts only the new one"},
		"another hub without one":  {Options{Hub: hubAddress, HubDevice: "nOTHER9CNTRL"}, "", ""},
		"another hub with its key": {Options{Hub: hubAddress, HubDevice: "nOTHER9CNTRL", ReleaseKey: second}, second, ""},
	} {
		t.Run(name, func(t *testing.T) {
			laptop := newMachine(t, "linux")
			laptop.mustInstall(t, Options{Hub: hubAddress, HubDevice: hubDevice, ReleaseKey: first})
			output := laptop.mustInstall(t, test.next)
			if key := laptop.values(t)[keySetting]; key != test.want {
				t.Fatalf("the key is %q, want %q", key, test.want)
			}
			if told := strings.Contains(output, "another key"); told != (test.told != "") || !strings.Contains(output, test.told) {
				t.Fatalf("the owner reads %s", output)
			}
		})
	}
}
