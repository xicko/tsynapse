package tell

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/chance"
	"github.com/xicko/tsynapse/server/internal/clock"
	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/running"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	LongestLine = 300

	longestCommand = 80
	usualPatience  = 2 * time.Minute
	oneTry         = 20 * time.Second
	firstDelay     = time.Second
	longestDelay   = 20 * time.Second
	largestAnswer  = 64 << 10
)

var (
	ErrOldHub = errors.New("this hub is too old to tell about commands. Update it")
	errAway   = errors.New("the hub does not answer")
)

type Finished struct {
	Command  string        `json:"command"`
	Code     int           `json:"exitCode"`
	LastLine string        `json:"lastLine,omitempty"`
	Took     time.Duration `json:"-"`
	Seconds  int64         `json:"tookSeconds"`
}

type Hub struct {
	requests *node.HubRequests
	patience time.Duration
	onWait   func(cause error)
}

func NewHub(settings config.Node, onWait func(cause error)) (*Hub, error) {
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	return &Hub{requests: requests, patience: usualPatience, onWait: onWait}, nil
}

func CommandOf(arguments []string) string {
	if slices.ContainsFunc(arguments[1:], isSecret) {
		arguments = arguments[:1]
	}
	return running.Shown(append([]string{filepath.Base(arguments[0])}, arguments[1:]...), longestCommand)
}

func isSecret(text string) bool { return secrecy.Guess(text) != secrecy.Nothing }

func (h *Hub) Tell(ctx context.Context, finished Finished) error {
	if isSecret(finished.LastLine) {
		finished.LastLine = ""
	}
	finished.Seconds = int64(finished.Took / time.Second)
	body, err := json.Marshal(finished)
	if err != nil {
		return fmt.Errorf("write what has ended: %w", err)
	}
	key := uuid.NewString()
	began := time.Now()
	for delay := firstDelay; ; delay = min(2*delay, longestDelay) {
		err = h.try(ctx, key, body)
		if !errors.Is(err, errAway) || ctx.Err() != nil || clock.AwakeSince(began) >= h.patience {
			return err
		}
		if delay == firstDelay {
			h.onWait(err)
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(delay/2 + chance.UpTo(delay/2)):
		}
	}
}

func (h *Hub) try(ctx context.Context, key string, body []byte) (err error) {
	ctx, cancel := context.WithTimeout(ctx, oneTry)
	defer cancel()
	header := http.Header{"Content-Type": {"application/json"}, "Idempotency-Key": {key}}
	response, err := h.requests.Do(ctx, node.Call{Method: http.MethodPost, Path: "/finished-commands", Header: header, Body: bytes.NewReader(body), Length: int64(len(body))})
	if err != nil {
		return fmt.Errorf("%w: %w", errAway, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	answer, _ := io.ReadAll(io.LimitReader(response.Body, largestAnswer))
	switch {
	case response.StatusCode == http.StatusAccepted:
		return nil
	case response.StatusCode == http.StatusNotFound || response.StatusCode == http.StatusMethodNotAllowed:
		return ErrOldHub
	case response.StatusCode >= http.StatusInternalServerError || response.StatusCode == http.StatusTooManyRequests:
		return fmt.Errorf("%w: it answered with %d", errAway, response.StatusCode)
	}
	var problem struct {
		Detail string `json:"detail"`
	}
	if json.Unmarshal(answer, &problem) == nil && problem.Detail != "" {
		return fmt.Errorf("the hub answers: %s", problem.Detail)
	}
	return fmt.Errorf("the hub answered with %d", response.StatusCode)
}
