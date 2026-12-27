package push

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/time/rate"

	"github.com/xicko/tsynapse/server/internal/config"
)

const (
	providerNtfy       = "ntfy"
	ntfyQuietPriority  = 2
	ntfyNormalPriority = 3
	ntfyUrgentPriority = 5
	ntfyUrgentTag      = "loudspeaker"

	mirroredAtOnce  = 20
	betweenMirrored = 10 * time.Minute
)

type ntfySender struct {
	client  *http.Client
	address string
	topic   string
	token   string
	pages   *pages
}

type ntfyMessage struct {
	Topic      string   `json:"topic"`
	Title      string   `json:"title"`
	Message    string   `json:"message"`
	Priority   int      `json:"priority"`
	Tags       []string `json:"tags,omitempty"`
	Click      string   `json:"click,omitempty"`
	SequenceID string   `json:"sequence_id"`
}

func openNtfy(client *http.Client, address, topic, token string, pages *pages) (*ntfySender, error) {
	if address == "" || topic == "" {
		return nil, errors.New("set both TSYN_NTFY_URL and TSYN_NTFY_TOPIC, or neither")
	}
	parsed, err := url.Parse(address)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return nil, errors.New("TSYN_NTFY_URL must be an http or https address")
	}
	return &ntfySender{client: client, address: address, topic: topic, token: token, pages: pages}, nil
}

func (n *ntfySender) send(ctx context.Context, outgoing message) error {
	payload := ntfyMessage{
		Topic:      n.topic,
		Title:      outgoing.title(),
		Message:    outgoing.body(),
		Priority:   ntfyNormalPriority,
		Click:      n.pages.linkTo(ctx, outgoing.Message),
		SequenceID: shortKey(outgoing.Key),
	}
	if outgoing.Quiet {
		payload.Priority = ntfyQuietPriority
	}
	if outgoing.Urgent {
		payload.Priority = ntfyUrgentPriority
		payload.Tags = []string{ntfyUrgentTag}
	}
	received, err := post(ctx, n.client, n.address, n.token, payload)
	if err != nil {
		return &failure{provider: providerNtfy, cause: err}
	}
	if received.accepted() {
		return nil
	}
	return &failure{provider: providerNtfy, status: received.status, retryAfter: received.retryAfter}
}

func mirroredShare(setting string) *rate.Limiter {
	switch setting {
	case config.NtfyAllMirrored:
		return rate.NewLimiter(rate.Inf, 0)
	case config.NtfyNoMirrored:
		return rate.NewLimiter(0, 0)
	default:
		return rate.NewLimiter(rate.Every(betweenMirrored), mirroredAtOnce)
	}
}
