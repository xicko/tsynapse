package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sendingPatience = time.Minute
	receiptLimit    = 64 << 10
)

var errNotSent = nodelink.Errorf(nodelink.CodeUnavailable, "the hub did not take this, try again in a moment")

type uploader func(ctx context.Context, name string, content []byte) (*http.Response, error)

func (u uploader) send(ctx context.Context, name string, content []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, sendingPatience)
	defer cancel()
	response, err := u(ctx, name, content)
	if err != nil {
		return "", errors.Join(errNotSent, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("%w: the hub answered with %d", errNotSent, response.StatusCode)
	}
	var stored struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, receiptLimit)).Decode(&stored); err != nil || !isPlainID(stored.ID) {
		return "", errors.Join(errNotSent, err)
	}
	return stored.ID, nil
}

func refused(err error) (nodelink.AgentCrewAnswer, error) {
	if reason, ok := errors.AsType[*nodelink.Error](err); ok {
		return nodelink.AgentCrewAnswer{Text: reason.Message, Failed: true}, nil
	}
	return nodelink.AgentCrewAnswer{}, err
}
