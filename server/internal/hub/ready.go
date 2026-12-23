package hub

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

const readyTimeout = 4 * time.Second

func CheckReady(ctx context.Context, settings config.Hub) error {
	ctx, cancel := context.WithTimeout(ctx, readyTimeout)
	defer cancel()
	response, err := askHub(ctx, settings, "/readyz")
	if err != nil {
		return err
	}
	if err := response.Body.Close(); err != nil {
		return fmt.Errorf("read the answer of the hub: %w", err)
	}
	if response.StatusCode != http.StatusNoContent {
		return fmt.Errorf("the hub is not ready: %s", response.Status)
	}
	return nil
}
