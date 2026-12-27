package comeback

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/node/wts"
)

const (
	mayLook     = windows.SERVICE_QUERY_STATUS | windows.SERVICE_QUERY_CONFIG
	systemRoot  = "%systemroot%"
	pathOfRoot  = `\systemroot`
	ownPrograms = "tsyn"
)

type services struct {
	folder string
	counts map[string]bool
}

func listers() map[Kind]Lister {
	return map[Kind]Lister{Service: (&services{counts: map[string]bool{}}).list, Port: portsOf(&processes.Holders{})}
}

func startOfComputer() (string, error) {
	loggedIn, err := wts.LogonOf(wts.OwnSession)
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(loggedIn, 10), nil
}

func (s *services) list(ctx context.Context) ([]Thing, error) {
	if s.folder == "" {
		folder, err := windows.GetSystemWindowsDirectory()
		if err != nil {
			return nil, fmt.Errorf("find the folder of Windows: %w", err)
		}
		s.folder = folder
	}
	handle, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT|windows.SC_MANAGER_ENUMERATE_SERVICE)
	if err != nil {
		return nil, fmt.Errorf("reach the services: %w", err)
	}
	manager := &mgr.Mgr{Handle: handle}
	defer func() { _ = manager.Disconnect() }()
	names, err := manager.ListServices()
	if err != nil {
		return nil, fmt.Errorf("list the services: %w", err)
	}
	var found []Thing
	for _, name := range names {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		matters, err := s.runs(manager, name)
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_SERVICE_DOES_NOT_EXIST) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("read about a service: %w", err)
		}
		if matters {
			found = append(found, Thing{Kind: Service, Name: name, OfSystem: true})
		}
	}
	return found, nil
}

func (s *services) runs(manager *mgr.Mgr, name string) (bool, error) {
	if counts, isKnown := s.counts[name]; isKnown && !counts {
		return false, nil
	}
	called, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false, err
	}
	handle, err := windows.OpenService(manager.Handle, called, mayLook)
	if err != nil {
		return false, err
	}
	service := &mgr.Service{Name: name, Handle: handle}
	defer func() { _ = service.Close() }()
	if _, isKnown := s.counts[name]; !isKnown {
		about, err := service.Config()
		if err != nil {
			return false, err
		}
		s.counts[name] = about.StartType == mgr.StartAutomatic && !isPartOfWindows(about.BinaryPathName, s.folder) && !strings.HasPrefix(strings.ToLower(name), ownPrograms)
	}
	now, err := service.Query()
	return s.counts[name] && now.State == svc.Running, err
}

func isPartOfWindows(program, folder string) bool {
	program = strings.ToLower(strings.TrimLeft(program, `"`))
	folder = strings.ToLower(folder)
	for _, root := range []string{folder, systemRoot, pathOfRoot} {
		if strings.HasPrefix(program, root+`\`) {
			return true
		}
	}
	return false
}
