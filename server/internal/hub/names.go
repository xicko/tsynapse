package hub

import (
	"context"
	"fmt"
	"strings"
)

func (h *Hub) ownNames(ctx context.Context) ([]string, error) {
	status, err := h.tailnet.StatusWithoutPeers(ctx)
	if err != nil {
		return nil, fmt.Errorf("ask tailscale for this computer's names: %w", err)
	}
	if status.Self == nil {
		return nil, fmt.Errorf("tailscale is not signed in")
	}
	full := strings.ToLower(strings.TrimSuffix(status.Self.DNSName, "."))
	short, _, _ := strings.Cut(full, ".")
	names := []string{full, short}
	for _, address := range status.Self.TailscaleIPs {
		names = append(names, address.String())
	}
	return names, nil
}
