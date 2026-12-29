package leftovers

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestTheCachesOfBuildsAreFound(t *testing.T) {
	t.Parallel()
	home, moved := t.TempDir(), t.TempDir()
	at := func(folder string, names ...string) string {
		path := filepath.Join(append([]string{folder}, names...)...)
		if err := os.MkdirAll(path, 0o700); err != nil {
			t.Fatal(err)
		}
		return path
	}
	builds, modules := at(home, "cache", "go-build"), at(home, "go", "pkg", "mod")
	gradle, cargo := at(home, ".gradle", "caches"), at(home, ".cargo", "registry")
	movedModules, movedCargo := at(moved, "pkg", "mod"), at(moved, "registry")
	for name, check := range map[string]struct {
		variables map[string]string
		want      []Cache
	}{
		"at their usual places": {nil, []Cache{
			{nodelink.CacheGoBuilds, builds}, {nodelink.CacheGoModules, modules}, {nodelink.CacheGradle, gradle}, {nodelink.CacheCargo, cargo},
		}},
		"moved by a variable": {map[string]string{"GOCACHE": moved, "GOPATH": moved + string(os.PathListSeparator) + home, "CARGO_HOME": moved}, []Cache{
			{nodelink.CacheGoBuilds, moved}, {nodelink.CacheGoModules, movedModules}, {nodelink.CacheGradle, gradle}, {nodelink.CacheCargo, movedCargo},
		}},
		"turned off or not there": {map[string]string{"GOCACHE": "off", "GOMODCACHE": filepath.Join(moved, "none"), "GRADLE_USER_HOME": moved}, []Cache{
			{nodelink.CacheCargo, cargo},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			around := Surroundings{Home: home, CacheHome: filepath.Join(home, "cache"), Variable: func(name string) string { return check.variables[name] }}
			if found := around.Caches(); !slices.Equal(found, check.want) {
				t.Fatalf("found %v, want %v", found, check.want)
			}
		})
	}
}
