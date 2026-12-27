package node

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"github.com/xicko/tsynapse/server/internal/node/lookout"
)

type awayReports struct {
	hub     Caller
	lookout *lookout.Keeper
	greeted chan struct{}
}

func (r *awayReports) begin() {
	if r != nil {
		close(r.greeted)
	}
}

func (r *awayReports) keep(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.greeted:
		return r.lookout.Report(ctx, r.hub)
	}
}

func (n *Node) askHub(ctx context.Context) error {
	n.mutex.Lock()
	hub := n.hub
	n.mutex.Unlock()
	address, err := url.JoinPath(n.address, "/readyz")
	if err != nil {
		return fmt.Errorf("read the address of the hub: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fmt.Errorf("ask the hub whether it is there: %w", err)
	}
	response, err := hub.client(0, func(string) {}).Do(request)
	if err != nil {
		return fmt.Errorf("ask the hub whether it is there: %w", err)
	}
	if err := response.Body.Close(); err != nil {
		return fmt.Errorf("ask the hub whether it is there: %w", err)
	}
	switch response.StatusCode {
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return fmt.Errorf("the hub is not ready: %s", response.Status)
	}
	return nil
}
