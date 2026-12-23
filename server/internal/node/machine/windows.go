package machine

import (
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	firstWindows11 = 22000
	workstation    = 1
)

type windowsFacts struct {
	maker, product, version string
	build                   uint32
	edition                 byte
	release                 string
	role                    uintptr
}

func (f windowsFacts) machine() nodelink.Machine {
	product := f.product
	if shortMaker(f.maker) == lenovo && meaningful(f.version) != "" {
		product = f.version
	}
	return nodelink.Machine{Kind: kindOfRole(f.role), Model: modelOf(f.maker, product), System: f.system()}
}

func (f windowsFacts) system() string {
	name := "Windows 10"
	switch {
	case f.edition != 0 && f.edition != workstation:
		name = "Windows Server"
	case f.build >= firstWindows11:
		name = "Windows 11"
	case f.build == 0:
		return "Windows"
	}
	return strings.TrimSpace(fmt.Sprintf("%s %s", name, f.release))
}

func kindOfRole(role uintptr) nodelink.MachineKind {
	switch role {
	case 1, 3:
		return nodelink.KindDesktop
	case 2:
		return nodelink.KindLaptop
	case 4, 5, 6, 7:
		return nodelink.KindServer
	case 8:
		return nodelink.KindTablet
	default:
		return nodelink.KindUnknown
	}
}
