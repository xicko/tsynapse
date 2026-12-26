package hub

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/httpx"
)

const (
	statusPath    = httpx.BasePath + "/hub/status"
	statusTimeout = 20 * time.Second
)

var errNotLetIn = errors.New("this computer may not use the hub. Look in the app under Settings > Hub, or name the login or tag of this computer in TSYN_ALLOWED_LOGINS or TSYN_ALLOWED_TAGS")

func ReadStatus(ctx context.Context, settings config.Hub) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, statusTimeout)
	defer cancel()
	response, err := askHub(ctx, settings, statusPath)
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode == http.StatusUnauthorized || response.StatusCode == http.StatusForbidden {
		return "", errNotLetIn
	}
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the hub answered %s", response.Status)
	}
	var status struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(response.Body).Decode(&status); err != nil {
		return "", fmt.Errorf("read the answer of the hub: %w", err)
	}
	return status.Text, nil
}

func askHub(ctx context.Context, settings config.Hub, path string) (*http.Response, error) {
	addresses, err := listenAddresses(ctx, settings, tailnetClient(settings))
	if err != nil {
		return nil, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+addresses[0]+path, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	response, err := client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("reach the hub: %w", err)
	}
	return response, nil
}
