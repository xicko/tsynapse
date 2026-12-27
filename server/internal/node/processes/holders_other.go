//go:build !linux

package processes

import (
	"context"
	"fmt"

	"github.com/shirou/gopsutil/v4/net"
)

type Holders struct{}

func (*Holders) Below(ctx context.Context, limit uint16) ([]Holder, error) {
	connections, err := net.ConnectionsWithContext(ctx, "tcp")
	if err != nil {
		return nil, fmt.Errorf("list the open ports: %w", err)
	}
	running, err := listRunning()
	if err != nil {
		return nil, err
	}
	var held []Holder
	for _, connection := range connections {
		place, isListening := placeOf(connection)
		if id := int(connection.Pid); isListening && place.Port() < limit && isForeign(running, id) && markOf(id) == "" {
			held = append(held, Holder{Port: place.Port(), Program: running[id].name})
		}
	}
	return inOrder(held), nil
}
