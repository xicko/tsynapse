package leftovers

import (
	"cmp"
	"os"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type Cache struct {
	Kind   nodelink.CacheKind
	Folder string
}

type Surroundings struct {
	Home      string
	CacheHome string
	Variable  func(name string) string
}

func UsualCaches() []Cache {
	around := Surroundings{Variable: os.Getenv}
	around.Home, _ = os.UserHomeDir()
	around.CacheHome, _ = os.UserCacheDir()
	return around.Caches()
}

func (s Surroundings) Caches() []Cache {
	below := func(folder string, names ...string) string {
		if folder == "" {
			return ""
		}
		return filepath.Join(append([]string{folder}, names...)...)
	}
	goPath := cmp.Or(firstOf(s.Variable("GOPATH")), below(s.Home, "go"))
	var found []Cache
	for _, cache := range []Cache{
		{nodelink.CacheGoBuilds, cmp.Or(s.Variable("GOCACHE"), below(s.CacheHome, "go-build"))},
		{nodelink.CacheGoModules, cmp.Or(s.Variable("GOMODCACHE"), below(goPath, "pkg", "mod"))},
		{nodelink.CacheGradle, below(cmp.Or(s.Variable("GRADLE_USER_HOME"), below(s.Home, ".gradle")), "caches")},
		{nodelink.CacheCargo, below(cmp.Or(s.Variable("CARGO_HOME"), below(s.Home, ".cargo")), "registry")},
	} {
		if details, err := os.Stat(cache.Folder); err == nil && details.IsDir() && filepath.IsAbs(cache.Folder) {
			found = append(found, cache)
		}
	}
	return found
}

func firstOf(list string) string {
	if folders := filepath.SplitList(list); len(folders) > 0 {
		return folders[0]
	}
	return ""
}
