package comeback

import (
	"context"

	"github.com/xicko/tsynapse/server/internal/node/processes"
)

const firstFleetingPort = 32768

func portsOf(holders *processes.Holders) Lister {
	return func(ctx context.Context) ([]Thing, error) {
		held, err := holders.Below(ctx, firstFleetingPort)
		if err != nil {
			return nil, err
		}
		var found []Thing
		for _, one := range held {
			found = append(found, Thing{Kind: Port, Name: one.Program, Port: one.Port})
		}
		return found, nil
	}
}
