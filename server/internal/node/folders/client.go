package folders

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	callTimeout   = 30 * time.Second
	largestAnswer = 8 << 20
)

type client struct {
	Address string `json:"address"`
	Key     string `json:"key"`
}

type status struct {
	ID    string          `json:"myID"`
	Calls map[string]dial `json:"lastDialStatus"`
}

type dial struct {
	Error *string `json:"error"`
}

func (c client) status(ctx context.Context) (told status, err error) {
	return told, c.call(ctx, http.MethodGet, "system/status", nil, &told)
}

func (c client) shutDown(ctx context.Context) error {
	return c.call(ctx, http.MethodPost, "system/shutdown", nil, nil)
}

func (c client) call(ctx context.Context, method, path string, body, result any) (err error) {
	ctx, cancel := context.WithTimeout(ctx, callTimeout)
	defer cancel()
	var content bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&content).Encode(body); err != nil {
			return err
		}
	}
	path, query, _ := strings.Cut(path, "?")
	address := url.URL{Scheme: "http", Host: c.Address, Path: "/rest/" + path, RawQuery: query}
	request, err := http.NewRequestWithContext(ctx, method, address.String(), &content)
	if err != nil {
		return err
	}
	request.Header.Set("X-API-Key", c.Key)
	request.Header.Set("Content-Type", "application/json")
	response, err := (&http.Client{Transport: &http.Transport{DisableKeepAlives: true}}).Do(request)
	if err != nil {
		return fmt.Errorf("ask Syncthing: %w", err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("ask Syncthing for %s: it answered with %d", path, response.StatusCode)
	}
	if result == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, largestAnswer)).Decode(result); err != nil {
		return fmt.Errorf("read what Syncthing answered: %w", err)
	}
	return nil
}
