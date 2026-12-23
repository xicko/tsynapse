package tsync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	answerTimeout   = 30 * time.Second
	downloadTimeout = 10 * time.Minute
	longestAnswer   = 4 << 10
)

var errSupabaseAddress = errors.New("the address of Supabase must look like https://name.supabase.co")

type Bucket struct {
	address *url.URL
	key     string
	client  *http.Client
}

func NewBucket(address, key string) (*Bucket, error) {
	parsed, err := url.Parse(strings.TrimSpace(address))
	if err != nil || parsed.Host == "" || parsed.User != nil || !isPrivate(parsed) {
		return nil, errSupabaseAddress
	}
	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: answerTimeout}).DialContext,
		TLSHandshakeTimeout:   answerTimeout,
		ResponseHeaderTimeout: answerTimeout,
		ForceAttemptHTTP2:     true,
	}
	return &Bucket{
		address: parsed,
		key:     strings.TrimSpace(key),
		client: &http.Client{
			Transport:     onlyGet{next: transport},
			Timeout:       downloadTimeout,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (b *Bucket) Open(ctx context.Context, file File) (io.ReadCloser, error) {
	segments := append([]string{file.Bucket}, strings.Split(file.Path, "/")...)
	if slices.ContainsFunc(segments, isUnsafe) {
		return nil, ErrOutside
	}
	target := b.address.JoinPath("storage", "v1", "object").JoinPath(escaped(segments)...)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), http.NoBody)
	if err != nil {
		return nil, ErrOutside
	}
	request.Header.Set("apikey", b.key)
	request.Header.Set("Authorization", "Bearer "+b.key)
	response, err := b.client.Do(request)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, ErrUnavailable
	}
	if response.StatusCode == http.StatusOK {
		return response.Body, nil
	}
	return nil, errors.Join(problemOf(statusOf(response)), response.Body.Close())
}

func statusOf(response *http.Response) int {
	if response.StatusCode != http.StatusBadRequest {
		return response.StatusCode
	}
	var answer struct {
		StatusCode json.RawMessage `json:"statusCode"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, longestAnswer)).Decode(&answer); err != nil {
		return response.StatusCode
	}
	status, err := strconv.Atoi(strings.Trim(string(answer.StatusCode), `"`))
	if err != nil {
		return response.StatusCode
	}
	return status
}

func problemOf(status int) error {
	switch status {
	case http.StatusNotFound:
		return ErrGone
	case http.StatusUnauthorized, http.StatusForbidden:
		return ErrRefused
	default:
		return ErrUnavailable
	}
}

type onlyGet struct {
	next http.RoundTripper
}

func (o onlyGet) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.Method != http.MethodGet {
		return nil, fmt.Errorf("tsync is only read, so a %s request was not sent", request.Method)
	}
	return o.next.RoundTrip(request)
}

func isPrivate(address *url.URL) bool {
	if address.Scheme == "https" {
		return true
	}
	host, err := netip.ParseAddr(address.Hostname())
	return address.Scheme == "http" && err == nil && host.IsLoopback()
}

func isUnsafe(segment string) bool {
	return segment == "" || segment == "." || segment == ".." || strings.ContainsAny(segment, "\\\x00")
}

func escaped(segments []string) []string {
	paths := make([]string, 0, len(segments))
	for _, segment := range segments {
		paths = append(paths, url.PathEscape(segment))
	}
	return paths
}
