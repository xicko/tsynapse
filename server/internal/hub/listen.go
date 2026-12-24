package hub

import (
	"context"
	"fmt"
	"log/slog"
	"net"
)

func listen(ctx context.Context, addresses []string, logger *slog.Logger) ([]net.Listener, error) {
	var listeners []net.Listener
	for index, address := range addresses {
		listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", address)
		switch {
		case err == nil:
			listeners = append(listeners, listener)
		case index == 0:
			return nil, fmt.Errorf("listen: %w", err)
		default:
			logger.Warn("the hub does not answer at one of its addresses", "address", address, "reason", err.Error())
		}
	}
	return listeners, nil
}
