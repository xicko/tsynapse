package machine

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func parseHardware(output []byte) (nodelink.MachineKind, string, error) {
	var report struct {
		Hardware []struct {
			Name string `json:"machine_name"`
			Chip string `json:"chip_type"`
		} `json:"SPHardwareDataType"`
	}
	if err := json.Unmarshal(output, &report); err != nil {
		return nodelink.KindUnknown, "", fmt.Errorf("read what kind of Mac this is: %w", err)
	}
	if len(report.Hardware) == 0 || report.Hardware[0].Name == "" {
		return nodelink.KindUnknown, "", nil
	}
	found := report.Hardware[0]
	kind := nodelink.KindDesktop
	if strings.HasPrefix(found.Name, "MacBook") {
		kind = nodelink.KindLaptop
	}
	return kind, strings.TrimSpace(found.Name + " " + strings.TrimPrefix(found.Chip, "Apple ")), nil
}
