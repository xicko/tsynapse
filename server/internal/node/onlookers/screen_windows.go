package onlookers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/xicko/tsynapse/server/internal/node/wts"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

type windowsSession struct{}

func thisScreen(*slog.Logger) source { return windowsSession{} }

func listPrograms(context.Context) ([]program, error) {
	snapshot, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, fmt.Errorf("list the programs: %w", err)
	}
	defer func() { _ = windows.CloseHandle(snapshot) }()
	var listed []program
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snapshot, &entry); err == nil; err = windows.Process32Next(snapshot, &entry) {
		listed = append(listed, program{id: int32(entry.ProcessID), name: windows.UTF16ToString(entry.ExeFile[:])})
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, fmt.Errorf("read the list of the programs: %w", err)
	}
	return listed, nil
}

func (windowsSession) look(context.Context, programs) ([]nodelink.ScreenView, error) {
	guest, isRemote, err := wts.GuestOf(wts.OwnSession)
	if err != nil || !isRemote {
		return nil, err
	}
	return []nodelink.ScreenView{{Way: nodelink.WayRemoteDesktop, From: plain(guest.Address), Since: guest.Since}}, nil
}
