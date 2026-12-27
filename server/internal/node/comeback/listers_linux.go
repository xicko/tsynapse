package comeback

import (
	"fmt"
	"os"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const startID = "/proc/sys/kernel/random/boot_id"

func listers() map[Kind]Lister {
	return map[Kind]Lister{Service: (&services{counts: map[string]bool{}}).list, Tmux: sessions, Port: portsOf(&processes.Holders{})}
}

func startOfComputer() (string, error) {
	id, err := os.ReadFile(startID)
	if err != nil {
		return "", fmt.Errorf("read the id of this start: %w", err)
	}
	return strings.TrimSpace(string(id)), nil
}
