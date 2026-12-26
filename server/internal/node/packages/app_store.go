package packages

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	storeReceipt = "Contents/_MASReceipt/receipt"
	numberField  = "kMDItemAppStoreAdamID"
	noNumber     = "(null)"
)

type appStore struct {
	folder string
	ask    func(ctx context.Context, program string, arguments ...string) (string, error)
}

func (a appStore) source() source {
	return source{manager: nodelink.ManagerAppStore, read: a.read}
}

func (a appStore) read(ctx context.Context) ([]nodelink.Package, error) {
	apps, err := appsUnder(a.folder)
	if err != nil {
		return nil, err
	}
	found := []nodelink.Package{}
	for _, app := range apps {
		if cameFromStore(app.path) {
			found = append(found, nodelink.Package{Name: app.name, Number: a.numberOf(ctx, app.path)})
		}
	}
	if len(found) == 0 {
		return nil, errAbsent
	}
	return found, ctx.Err()
}

func cameFromStore(path string) bool {
	_, err := os.Stat(filepath.Join(path, filepath.FromSlash(storeReceipt)))
	return err == nil
}

func (a appStore) numberOf(ctx context.Context, path string) string {
	said, err := a.ask(ctx, "/usr/bin/mdls", "-raw", "-name", numberField, path)
	number := strings.TrimSpace(said)
	if err != nil || number == noNumber {
		return ""
	}
	return number
}
