package comeback

import (
	"context"
	"fmt"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc/mgr"
)

func mayStart(one Thing) bool {
	service, err := openToStart(one)
	if err != nil {
		return false
	}
	return service.Close() == nil
}

func startService(_ context.Context, one Thing) error {
	service, err := openToStart(one)
	if err != nil {
		return err
	}
	defer func() { _ = service.Close() }()
	if err := service.Start(); err != nil {
		return fmt.Errorf("start a service: %w", err)
	}
	return nil
}

func openToStart(one Thing) (*mgr.Service, error) {
	name, err := windows.UTF16PtrFromString(one.Name)
	if err != nil {
		return nil, fmt.Errorf("name a service: %w", err)
	}
	manager, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return nil, fmt.Errorf("reach the services: %w", err)
	}
	defer func() { _ = windows.CloseServiceHandle(manager) }()
	handle, err := windows.OpenService(manager, name, windows.SERVICE_START)
	if err != nil {
		return nil, fmt.Errorf("open a service: %w", err)
	}
	return &mgr.Service{Name: one.Name, Handle: handle}, nil
}
