package packages

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	communitySource = "winget"
	storeSource     = "msstore"
)

var (
	errWinget      = errors.New("winget did not say what is installed")
	errWithoutMore = errors.New("winget did not say what came from the Microsoft Store")
)

func findWinget(ctx context.Context) (string, error) {
	if path, err := tools.Find(ctx, "winget"); err == nil {
		return path, nil
	}
	return exec.LookPath(filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "WindowsApps", "winget.exe"))
}

type wingetList struct {
	Sources []struct {
		Packages []struct {
			PackageIdentifier string `json:"PackageIdentifier"`
		} `json:"Packages"`
		SourceDetails struct {
			Name string `json:"Name"`
		} `json:"SourceDetails"`
	} `json:"Sources"`
}

type winget struct {
	program func(ctx context.Context) (string, error)
	ask     func(ctx context.Context, program string, arguments ...string) (string, error)
}

func (w winget) source() source {
	return source{manager: nodelink.ManagerWinget, read: w.read}
}

func (w winget) read(ctx context.Context) ([]nodelink.Package, error) {
	program, err := w.program(ctx)
	if err != nil {
		return nil, errAbsent
	}
	folder, err := os.MkdirTemp("", "tsyn-packages-*")
	if err != nil {
		return nil, errWinget
	}
	defer func() { _ = os.RemoveAll(folder) }()
	if found, err := w.export(ctx, program, folder, "all.json"); err == nil {
		return found, nil
	}
	found, err := w.export(ctx, program, folder, "community.json", "--source", communitySource)
	if err != nil {
		return nil, errWinget
	}
	return found, errWithoutMore
}

func (w winget) export(ctx context.Context, program, folder, name string, more ...string) ([]nodelink.Package, error) {
	arguments := append([]string{"export", "--output", filepath.Join(folder, name), "--disable-interactivity", "--nowarn"}, more...)
	if _, err := w.ask(ctx, program, arguments...); err != nil {
		return nil, err
	}
	file, err := os.OpenInRoot(folder, name)
	if err != nil {
		return nil, errWinget
	}
	defer func() { _ = file.Close() }()
	written, err := io.ReadAll(io.LimitReader(file, largestAnswer))
	if err != nil {
		return nil, errWinget
	}
	return parseWinget(written)
}

func parseWinget(written []byte) ([]nodelink.Package, error) {
	var list wingetList
	if err := json.Unmarshal(bytes.TrimPrefix(written, []byte("\ufeff")), &list); err != nil {
		return nil, errWinget
	}
	found := []nodelink.Package{}
	for _, source := range list.Sources {
		var kind nodelink.PackageKind
		switch source.SourceDetails.Name {
		case communitySource:
		case storeSource:
			kind = nodelink.PackageStore
		default:
			continue
		}
		for _, listed := range source.Packages {
			found = append(found, nodelink.Package{Name: listed.PackageIdentifier, Kind: kind})
		}
	}
	return found, nil
}
