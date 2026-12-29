package comeback

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"github.com/xicko/tsynapse/server/internal/node/processes"
	"github.com/xicko/tsynapse/server/internal/printed"
)

const (
	launchctl    = "/bin/launchctl"
	startID      = "kern.bootsessionuuid"
	notRunning   = "-"
	partsOfALine = 3
	patience     = 10 * time.Second
)

var notMissed = []string{"com.apple.", "application.", "com.xicko.tsynapse"}

func listers() map[Kind]Lister {
	return map[Kind]Lister{Service: services, Tmux: sessions, Port: portsOf(&processes.Holders{})}
}

func startOfComputer() (string, error) {
	id, err := unix.Sysctl(startID)
	if err != nil {
		return "", fmt.Errorf("read the id of this start: %w", err)
	}
	return id, nil
}

func services(ctx context.Context) ([]Thing, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	listed, err := printed.Answer(exec.CommandContext(ctx, launchctl, "list"))
	if err != nil {
		return nil, fmt.Errorf("list the services: %w", err)
	}
	return servicesIn(string(listed)), nil
}

func servicesIn(listed string) []Thing {
	var found []Thing
	for line := range strings.Lines(listed) {
		parts := strings.Split(strings.TrimSpace(line), "\t")
		if len(parts) != partsOfALine || parts[0] == notRunning || parts[0] == "PID" || isNotMissed(parts[2]) {
			continue
		}
		found = append(found, Thing{Kind: Service, Name: parts[2]})
	}
	return found
}

func isNotMissed(label string) bool {
	for _, start := range notMissed {
		if strings.HasPrefix(label, start) {
			return true
		}
	}
	return false
}
