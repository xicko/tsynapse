package packages

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const patience = 90 * time.Second

var errAbsent = errors.New("this computer does not have the package manager")

type source struct {
	manager nodelink.PackageManager
	read    func(ctx context.Context) ([]nodelink.Package, error)
}

func Handle(ctx context.Context, _ json.RawMessage, _ *nodelink.Stream) (any, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	return collect(ctx, sources()), nil
}

func collect(ctx context.Context, sources []source) nodelink.PackageLists {
	collected := nodelink.PackageLists{Lists: []nodelink.PackageList{}}
	for _, source := range sources {
		found, err := source.read(ctx)
		if errors.Is(err, errAbsent) {
			continue
		}
		list := nodelink.PackageList{Manager: source.manager, Packages: tidy(source.manager, found)}
		if err != nil {
			list.Problem = err.Error()
		}
		if len(list.Packages) > nodelink.MostPackages {
			list.Packages = list.Packages[:nodelink.MostPackages]
			list.Problem = "there are more programs than the hub keeps"
		}
		collected.Lists = append(collected.Lists, list)
	}
	return collected
}

func tidy(manager nodelink.PackageManager, found []nodelink.Package) []nodelink.Package {
	named := []nodelink.Package{}
	for _, entry := range found {
		if entry.IsOnlyAName(manager) {
			named = append(named, entry)
		}
	}
	slices.SortFunc(named, func(a, b nodelink.Package) int {
		return cmp.Or(cmp.Compare(a.Kind, b.Kind), strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), strings.Compare(a.Name, b.Name))
	})
	return slices.Compact(named)
}
