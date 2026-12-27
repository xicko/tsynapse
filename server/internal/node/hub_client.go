package node

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	requestTimeout = 20 * time.Second
	largestAnswer  = 16 << 20
)

var ErrUnknownPath = errors.New("the hub does not know")

type HubClient struct {
	address  *url.URL
	events   dialer
	requests *http.Client
}

func NewHubClient(settings config.Node) (*HubClient, error) {
	address, err := url.Parse(settings.HubURL)
	if err != nil {
		return nil, fmt.Errorf("TSYN_HUB_URL: %w", err)
	}
	sockets, err := socketAddress(settings.HubURL)
	if err != nil {
		return nil, err
	}
	hub := newDialer(settings, sockets.JoinPath("/events").String(), NewTailnet(settings))
	return &HubClient{address: address.JoinPath("/api/v1"), events: hub, requests: hub.client(0, func(string) {})}, nil
}

func (c *HubClient) Events(ctx context.Context) (*websocket.Conn, string, error) {
	return c.events.dial(ctx)
}

func (c *HubClient) Put(ctx context.Context, path string, body any) error {
	return c.send(ctx, http.MethodPut, path, body)
}

func (c *HubClient) Post(ctx context.Context, path string, body any) error {
	return c.send(ctx, http.MethodPost, path, body)
}

func (c *HubClient) send(ctx context.Context, method, path string, body any) (err error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	content, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("write what the hub shall know: %w", err)
	}
	address := *c.address
	address.Path += path
	request, err := http.NewRequestWithContext(ctx, method, address.String(), bytes.NewReader(content))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.requests.Do(request)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	switch response.StatusCode {
	case http.StatusNoContent, http.StatusOK:
		return nil
	case http.StatusNotFound, http.StatusMethodNotAllowed:
		return fmt.Errorf("%w %s", ErrUnknownPath, path)
	default:
		return fmt.Errorf("the hub answered %s with %d", path, response.StatusCode)
	}
}

func (c *HubClient) Read(ctx context.Context, path string, query url.Values, result any) (err error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	unreadable := fmt.Errorf("the answer of the hub to %s cannot be read", path)
	var answered atomic.Bool
	ctx = httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{GotFirstResponseByte: func() { answered.Store(true) }})
	address := *c.address
	address.Path += path
	address.RawQuery = query.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return err
	}
	request.Header.Set("Accept-Encoding", "gzip")
	response, err := c.requests.Do(request)
	if err != nil && answered.Load() {
		return unreadable
	}
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	if response.StatusCode == http.StatusNotFound {
		return fmt.Errorf("%w %s", ErrUnknownPath, path)
	}
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the hub answered %s with %d", path, response.StatusCode)
	}
	if unpack(response) != nil {
		return unreadable
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, largestAnswer))
	if err != nil {
		return fmt.Errorf("read the answer of the hub to %s: %w", path, err)
	}
	if json.Unmarshal(content, result) != nil {
		return unreadable
	}
	return nil
}
