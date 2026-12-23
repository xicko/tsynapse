package node

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const keptConnection = 10 * time.Second

type HubRequests struct {
	address *url.URL
	client  *http.Client
}

func NewHubRequests(settings config.Node) (*HubRequests, error) {
	address, err := url.Parse(settings.HubURL)
	if err != nil {
		return nil, fmt.Errorf("TSYN_HUB_URL: %w", err)
	}
	hub := dialer{device: settings.HubDevice, tailnet: NewTailnet(settings)}
	return &HubRequests{address: address.JoinPath("/api/v1"), client: hub.client(keptConnection, func(string) {})}, nil
}

func NewTailnet(settings config.Node) identity.Tailscale {
	return identity.NewTailscale(tailnetClient(settings))
}

func (h *HubRequests) FileContent(ctx context.Context, fileID string, offset int64) (*http.Response, error) {
	id, err := uuid.Parse(fileID)
	if err != nil {
		return nil, fmt.Errorf("read the id of a file: %w", err)
	}
	address := *h.address
	address.Path += "/files/" + id.String() + "/content"
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("ask the hub for a file: %w", err)
	}
	request.Header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
	response, err := h.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ask the hub for a file: %w", err)
	}
	return response, nil
}
