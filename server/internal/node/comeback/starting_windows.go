package comeback

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

const (
	mayBegin  = windows.SERVICE_START | windows.SERVICE_QUERY_STATUS
	lookAgain = 200 * time.Millisecond
)

var errStopped = errors.New("start a service: it stopped again")

func mayStart(one Thing) bool {
	service, err := openToStart(one)
	if err != nil {
		return false
	}
	return service.Close() == nil
}

func startService(ctx context.Context, one Thing) error {
	service, err := openToStart(one)
	if err != nil {
		return err
	}
	defer func() { _ = service.Close() }()
	if err := service.Start(); err != nil {
		return fmt.Errorf("start a service: %w", err)
	}
	return untilItRuns(ctx, service.Query)
}

func untilItRuns(ctx context.Context, ask func() (svc.Status, error)) error {
	for {
		now, err := ask()
		switch {
		case err != nil:
			return fmt.Errorf("look at a service that starts: %w", err)
		case now.State == svc.Running:
			return nil
		case now.State == svc.Stopped:
			return errStopped
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("wait for a service: %w", ctx.Err())
		case <-time.After(lookAgain):
		}
	}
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
	handle, err := windows.OpenService(manager, name, mayBegin)
	if err != nil {
		return nil, fmt.Errorf("open a service: %w", err)
	}
	return &mgr.Service{Name: one.Name, Handle: handle}, nil
}
