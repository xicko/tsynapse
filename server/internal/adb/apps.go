package adb

import (
	"cmp"
	"context"
	_ "embed"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	exitNotInstalled  = 3
	exitNothingToOpen = 4
	exitStays         = 5

	neverUsed = "1971"
)

var (
	//go:embed apps.sh
	listAppsScript string
	//go:embed act_on_app.sh
	actOnAppScript string

	appSection     = regexp.MustCompile(`^== (launcher|installed|used)$`)
	launcherLine   = regexp.MustCompile(`^\s*([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z0-9_]+)+)/\S+$`)
	installedLine  = regexp.MustCompile(`^package:([A-Za-z][A-Za-z0-9_]*(?:\.[A-Za-z0-9_]+)+)$`)
	lastUsedLine   = regexp.MustCompile(`^(\S+) (\d{4}-\d{2}-\d{2} \d{2}:\d{2}:\d{2})$`)
	problemsOfApps = map[int]error{
		exitNotInstalled:  huma.Error404NotFound("This app is not on the phone anymore."),
		exitNothingToOpen: huma.Error409Conflict("This app has nothing to open."),
		exitStays:         huma.NewError(http.StatusBadGateway, "The phone did not uninstall this app. Some apps, such as a device admin app, have to be uninstalled on the phone itself."),
	}
)

type DeviceApp struct {
	Package string `json:"package"`
	Name    string `json:"name,omitempty" doc:"Known when the app sent a notification to this hub before"`
	System  bool   `json:"system,omitempty" doc:"It came with the phone and cannot be uninstalled"`
}

type DeviceAppList struct {
	Items []DeviceApp `json:"items" nullable:"false" doc:"The app that was used last comes first"`
}

type ActOnAppInput struct {
	PathInput
	Package string `path:"package" maxLength:"255" pattern:"^[A-Za-z][A-Za-z0-9_]*([.][A-Za-z0-9_]+)+$"`
	Body    struct {
		Action string `json:"action" enum:"open,stop,info,uninstall" doc:"info opens the page of the app in the settings of the phone"`
	}
}

type installedApp struct {
	DeviceApp
	lastUsed string
}

func (s *Service) listApps(ctx context.Context, input *PathInput) (*core.Output[DeviceAppList], error) {
	device, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	_, result, err := s.perform(ctx, device, order{arguments: []string{"shell", listAppsScript}})
	if err != nil {
		return nil, err
	}
	found := parseApps(result.Output)
	if len(found) == 0 {
		return nil, huma.NewError(http.StatusBadGateway, "The phone did not list its apps.")
	}
	packages := make([]string, 0, len(found))
	for _, app := range found {
		packages = append(packages, app.Package)
	}
	names, err := s.dependencies.AppNames.NamesOf(ctx, packages)
	if err != nil {
		return nil, err
	}
	for index := range found {
		found[index].Name = names[found[index].Package]
	}
	return &core.Output[DeviceAppList]{Body: DeviceAppList{Items: inOrder(found)}}, nil
}

func parseApps(output string) []installedApp {
	section := ""
	launcher, installed, used := map[string]bool{}, map[string]bool{}, map[string]string{}
	for line := range strings.Lines(output) {
		line = strings.TrimRight(line, "\r\n")
		if header := appSection.FindStringSubmatch(line); header != nil {
			section = header[1]
			continue
		}
		switch section {
		case "launcher":
			if app := launcherLine.FindStringSubmatch(line); app != nil {
				launcher[app[1]] = true
			}
		case "installed":
			if app := installedLine.FindStringSubmatch(line); app != nil {
				installed[app[1]] = true
			}
		case "used":
			if use := lastUsedLine.FindStringSubmatch(line); use != nil && use[2] > neverUsed {
				used[use[1]] = max(used[use[1]], use[2])
			}
		}
	}
	var found []installedApp
	for name := range installed {
		found = append(found, installedApp{DeviceApp: DeviceApp{Package: name}, lastUsed: used[name]})
	}
	for name := range launcher {
		if !installed[name] {
			found = append(found, installedApp{DeviceApp: DeviceApp{Package: name, System: true}, lastUsed: used[name]})
		}
	}
	return found
}

func inOrder(found []installedApp) []DeviceApp {
	slices.SortFunc(found, func(a, b installedApp) int {
		return cmp.Or(
			cmp.Compare(b.lastUsed, a.lastUsed),
			cmp.Compare(strings.ToLower(cmp.Or(a.Name, a.Package)), strings.ToLower(cmp.Or(b.Name, b.Package))),
			cmp.Compare(a.Package, b.Package),
		)
	})
	items := make([]DeviceApp, 0, len(found))
	for _, app := range found {
		items = append(items, app.DeviceApp)
	}
	return items
}

func (s *Service) actOnApp(ctx context.Context, input *ActOnAppInput) (*core.Empty, error) {
	device, err := s.find(ctx, input.DeviceID)
	if err != nil {
		return nil, err
	}
	script := "package=" + input.Package + "\naction=" + input.Body.Action + "\n" + actOnAppScript
	_, result, err := s.perform(ctx, device, order{arguments: []string{"shell", script}, finishes: true})
	problem := err
	if err == nil {
		problem = problemIn(result, problemsOfApps, "The phone did not do this.")
	}
	s.record(ctx, "adb.app."+input.Body.Action, device.deviceID, outcomeOf(problem))
	if err == nil {
		s.noteUse(ctx, device.deviceID)
	}
	return nil, problem
}
