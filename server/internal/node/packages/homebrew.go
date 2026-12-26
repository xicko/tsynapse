package packages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	receiptName    = "INSTALL_RECEIPT.json"
	largestReceipt = 8 << 20
)

var (
	homebrewFolders = []string{"/opt/homebrew", "/usr/local", "/home/linuxbrew/.linuxbrew"}
	ownTaps         = []string{"", "homebrew/core", "homebrew/cask"}

	errReceipts = errors.New("some receipts of Homebrew could not be read, so programs may be missing")
)

type receipt struct {
	Requested *bool `json:"installed_on_request"`
	Source    struct {
		Tap string `json:"tap"`
	} `json:"source"`
	Artifacts any `json:"uninstall_artifacts"`
}

func homebrew(folders []string) source {
	return source{manager: nodelink.ManagerHomebrew, read: func(ctx context.Context) ([]nodelink.Package, error) {
		return readHomebrew(ctx, folders)
	}}
}

func findBrew(folders []string) string {
	for _, folder := range folders {
		program := filepath.Join(folder, "bin", "brew")
		if _, err := os.Stat(program); err == nil {
			return program
		}
	}
	return ""
}

func readHomebrew(ctx context.Context, folders []string) ([]nodelink.Package, error) {
	found, isThere, problem := []nodelink.Package{}, false, error(nil)
	for _, folder := range folders {
		if findBrew([]string{folder}) == "" {
			continue
		}
		isThere = true
		formulae, unreadFormulae := readKegs(ctx, filepath.Join(folder, "Cellar"))
		casks, unreadCasks := readCasks(ctx, filepath.Join(folder, "Caskroom"))
		found = slices.Concat(found, formulae, casks)
		problem = errors.Join(problem, unreadFormulae, unreadCasks)
	}
	if !isThere {
		return nil, errAbsent
	}
	if problem != nil {
		return found, errReceipts
	}
	return found, ctx.Err()
}

func readKegs(ctx context.Context, cellar string) (found []nodelink.Package, problem error) {
	names, problem := foldersIn(cellar)
	for _, name := range names {
		if ctx.Err() != nil {
			return found, ctx.Err()
		}
		versions, err := foldersIn(filepath.Join(cellar, name))
		problem = errors.Join(problem, err)
		for _, version := range versions {
			read, err := readReceipt(cellar, filepath.Join(name, version, receiptName))
			problem = errors.Join(problem, err)
			if read.Requested != nil && *read.Requested {
				found = append(found, nodelink.Package{Name: read.nameOf(name), Kind: nodelink.PackageFormula})
			}
		}
	}
	return found, problem
}

func readCasks(ctx context.Context, room string) (found []nodelink.Package, problem error) {
	names, problem := foldersIn(room)
	for _, name := range names {
		if ctx.Err() != nil {
			return found, ctx.Err()
		}
		read, err := readReceipt(room, filepath.Join(name, ".metadata", receiptName))
		problem = errors.Join(problem, err)
		if read.Requested == nil || *read.Requested {
			found = append(found, nodelink.Package{Name: read.nameOf(name), Kind: nodelink.PackageCask})
		}
	}
	return found, problem
}

func (r receipt) nameOf(name string) string {
	if slices.Contains(ownTaps, r.Source.Tap) {
		return name
	}
	return r.Source.Tap + "/" + name
}

func foldersIn(folder string) ([]string, error) {
	entries, err := os.ReadDir(folder)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("list a folder of Homebrew: %w", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() && !strings.HasPrefix(entry.Name(), ".") {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

func readReceipt(folder, path string) (read receipt, err error) {
	file, err := os.OpenInRoot(folder, path)
	if errors.Is(err, os.ErrNotExist) {
		return receipt{}, nil
	}
	if err != nil {
		return receipt{}, fmt.Errorf("open a receipt of Homebrew: %w", err)
	}
	defer func() { _ = file.Close() }()
	if err := json.NewDecoder(io.LimitReader(file, largestReceipt)).Decode(&read); err != nil {
		return receipt{}, fmt.Errorf("read a receipt of Homebrew: %w", err)
	}
	return read, nil
}
