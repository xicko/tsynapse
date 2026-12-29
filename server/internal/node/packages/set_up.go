package packages

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/tools"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const setUpFolder = "set-up"

var (
	errNotValid = nodelink.Errorf(nodelink.CodeInvalid, "the list of programs is not valid")
	errNoPlace  = nodelink.Errorf(nodelink.CodeUnavailable, "the list could not be written on this computer")
)

type list struct {
	name    string
	content string
	command func(path string) (string, error)
}

type setUp struct {
	settings string
	brew     func() string
	apt      func() string
	winget   func(ctx context.Context) (string, error)
}

func SetUp(settings string) nodelink.Handler {
	return setUp{
		settings: settings,
		brew:     func() string { return findBrew(homebrewFolders) },
		apt:      findAPT,
		winget:   tools.FindWinget,
	}.handle
}

func findAPT() string {
	path, err := exec.LookPath("apt-get")
	if err != nil {
		return ""
	}
	return path
}

func (s setUp) handle(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.PackageLists
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, errNotValid
	}
	lists, err := s.plan(ctx, asked.Lists)
	if err != nil {
		return nil, err
	}
	commands := []string{}
	for _, planned := range lists {
		path, err := s.write(planned)
		if err != nil {
			return nil, errNoPlace
		}
		command, err := planned.command(path)
		if err != nil {
			return nil, err
		}
		commands = append(commands, command)
	}
	return nodelink.PackageCommand{Command: strings.Join(commands, "; ")}, nil
}

func (s setUp) plan(ctx context.Context, asked []nodelink.PackageList) ([]list, error) {
	chosen := map[nodelink.PackageManager][]nodelink.Package{}
	for _, one := range asked {
		for _, entry := range one.Packages {
			if !entry.IsOnlyAName(one.Manager) {
				return nil, errNotValid
			}
		}
		chosen[one.Manager] = append(chosen[one.Manager], one.Packages...)
	}
	lists := []list{}
	if names := chosen[nodelink.ManagerAPT]; len(names) > 0 {
		if s.apt() == "" {
			return nil, isMissing("apt")
		}
		lists = append(lists, aptList(names))
	}
	formulae, apps := chosen[nodelink.ManagerHomebrew], chosen[nodelink.ManagerAppStore]
	if len(formulae)+len(apps) > 0 {
		brew := s.brew()
		if brew == "" {
			return nil, isMissing("Homebrew")
		}
		file, err := brewfile(brew, formulae, apps)
		if err != nil {
			return nil, err
		}
		lists = append(lists, file)
	}
	if names := chosen[nodelink.ManagerWinget]; len(names) > 0 {
		if _, err := s.winget(ctx); err != nil {
			return nil, isMissing("winget")
		}
		file, err := wingetFile(names)
		if err != nil {
			return nil, err
		}
		lists = append(lists, file)
	}
	if len(lists) == 0 {
		return nil, errNotValid
	}
	return lists, nil
}

func isMissing(manager string) error {
	return nodelink.Errorf(nodelink.CodeNotFound, "%s is not installed on this computer", manager)
}

func (s setUp) write(planned list) (string, error) {
	if s.settings == "" {
		return "", errNoPlace
	}
	folder := filepath.Join(s.settings, setUpFolder)
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return "", fmt.Errorf("make the folder for the list: %w", err)
	}
	root, err := os.OpenRoot(folder)
	if err != nil {
		return "", fmt.Errorf("open the folder for the list: %w", err)
	}
	defer func() { _ = root.Close() }()
	unfinished := planned.name + ".new"
	if err := root.WriteFile(unfinished, []byte(planned.content), 0o600); err != nil {
		return "", fmt.Errorf("write the list: %w", err)
	}
	if err := root.Rename(unfinished, planned.name); err != nil {
		return "", fmt.Errorf("put the list in place: %w", err)
	}
	return filepath.Join(folder, planned.name), nil
}
