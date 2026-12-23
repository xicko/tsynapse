package machine

import (
	"context"
	"syscall"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const secondRoleVersion = 2

var platformRole = syscall.NewLazyDLL("powrprof.dll").NewProc("PowerDeterminePlatformRoleEx")

func Read(context.Context) nodelink.Machine {
	board := `HARDWARE\DESCRIPTION\System\BIOS`
	version := windows.RtlGetVersion()
	facts := windowsFacts{
		maker:   registryText(board, "SystemManufacturer"),
		product: registryText(board, "SystemProductName"),
		version: registryText(board, "SystemVersion"),
		build:   version.BuildNumber,
		edition: version.ProductType,
		release: registryText(`SOFTWARE\Microsoft\Windows NT\CurrentVersion`, "DisplayVersion"),
	}
	if platformRole.Find() == nil {
		facts.role, _, _ = platformRole.Call(secondRoleVersion)
	}
	return facts.machine()
}

func registryText(path, name string) string {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, path, registry.QUERY_VALUE)
	if err != nil {
		return ""
	}
	defer key.Close()
	text, _, err := key.GetStringValue(name)
	if err != nil {
		return ""
	}
	return text
}
