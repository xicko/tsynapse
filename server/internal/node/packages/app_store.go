package packages

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	appFolder    = "/Applications"
	appEnding    = ".app"
	storeReceipt = "Contents/_MASReceipt/receipt"
	numberField  = "kMDItemAppStoreAdamID"
	noNumber     = "(null)"
)

var errApps = errors.New("the folder for programs could not be read")

type appStore struct {
	folder string
	ask    func(ctx context.Context, program string, arguments ...string) (string, error)
}

func (a appStore) source() source {
	return source{manager: nodelink.ManagerAppStore, read: a.read}
}

func (a appStore) read(ctx context.Context) ([]nodelink.Package, error) {
	entries, err := os.ReadDir(a.folder)
	if err != nil {
		return nil, errApps
	}
	found := []nodelink.Package{}
	for _, entry := range entries {
		name, isApp := strings.CutSuffix(entry.Name(), appEnding)
		path := filepath.Join(a.folder, entry.Name())
		if !isApp || !cameFromStore(path) {
			continue
		}
		found = append(found, nodelink.Package{Name: name, Number: a.numberOf(ctx, path)})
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
