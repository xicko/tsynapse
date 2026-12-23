package push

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

const answerLimit = 64 << 10

type failure struct {
	provider   string
	status     int
	code       string
	cause      error
	outdated   bool
	retryAfter string
	leastDelay time.Duration
}

func (f *failure) Error() string {
	if f.cause != nil {
		return fmt.Sprintf("reach %s: %v", f.provider, f.cause)
	}
	return strings.TrimSpace(fmt.Sprintf("%s answered %d %s", f.provider, f.status, f.code))
}

func (f *failure) temporary() bool {
	return f.cause != nil || f.outdated || f.status == http.StatusTooManyRequests || f.status >= http.StatusInternalServerError
}

func (f *failure) namesDelay() bool {
	return f.retryAfter != "" || f.leastDelay > 0
}

type answer struct {
	status     int
	retryAfter string
	body       []byte
}

func (a answer) accepted() bool {
	return a.status >= http.StatusOK && a.status < http.StatusMultipleChoices
}

func newClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout: timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}

func post(ctx context.Context, client *http.Client, address, bearer string, payload any) (answer, error) {
	encoded, err := json.Marshal(payload)
	if err != nil {
		return answer{}, fmt.Errorf("encode a push message: %w", err)
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address, bytes.NewReader(encoded))
	if err != nil {
		return answer{}, fmt.Errorf("prepare a push message: %w", withoutAddress(err))
	}
	request.Header.Set("Content-Type", "application/json")
	if bearer != "" {
		request.Header.Set("Authorization", "Bearer "+bearer)
	}
	response, err := client.Do(request)
	if err != nil {
		return answer{}, withoutAddress(err)
	}
	defer func() { _ = response.Body.Close() }()
	received := answer{status: response.StatusCode, retryAfter: response.Header.Get("Retry-After")}
	if body, err := io.ReadAll(io.LimitReader(response.Body, answerLimit)); err == nil {
		received.body = body
	}
	return received, nil
}

func withoutAddress(err error) error {
	var addressed *url.Error
	if errors.As(err, &addressed) {
		return addressed.Err
	}
	return err
}
