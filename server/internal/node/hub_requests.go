package node

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/identity"
)

const keptConnection = 10 * time.Second

type HubRequests struct {
	root    *url.URL
	address *url.URL
	client  *http.Client
}

func NewHubRequests(settings config.Node) (*HubRequests, error) {
	address, err := url.Parse(settings.HubURL)
	if err != nil {
		return nil, fmt.Errorf("TSYN_HUB_URL: %w", err)
	}
	hub := newDialer(settings, "", NewTailnet(settings))
	return &HubRequests{root: address, address: address.JoinPath("/api/v1"), client: hub.client(keptConnection, func(string) {})}, nil
}

func NewTailnet(settings config.Node) identity.Tailscale {
	return identity.NewTailscale(tailnetClient(settings))
}

func (h *HubRequests) FileContent(ctx context.Context, fileID string, offset int64) (*http.Response, error) {
	id, err := uuid.Parse(fileID)
	if err != nil {
		return nil, fmt.Errorf("read the id of a file: %w", err)
	}
	address := *h.address
	address.Path += "/files/" + id.String() + "/content"
	return h.get(ctx, address, http.Header{"Range": {fmt.Sprintf("bytes=%d-", offset)}})
}

func (h *HubRequests) AgentAttachment(ctx context.Context, attachmentID string) (*http.Response, error) {
	id, err := uuid.Parse(attachmentID)
	if err != nil {
		return nil, fmt.Errorf("read the id of an attachment: %w", err)
	}
	address := *h.address
	address.Path += "/agent-attachments/" + id.String() + "/content"
	return h.get(ctx, address, http.Header{})
}

func (h *HubRequests) AddAgentAttachment(ctx context.Context, name string, content []byte) (*http.Response, error) {
	address := *h.address
	address.Path += "/agent-attachments"
	address.RawQuery = url.Values{"name": {name}}.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address.String(), bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("send a file to the hub: %w", err)
	}
	request.Header.Set("Content-Type", "application/octet-stream")
	response, err := h.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("send a file to the hub: %w", err)
	}
	return response, nil
}

func (h *HubRequests) Rest(ctx context.Context, path string, offset int64) (*http.Response, error) {
	address := *h.address
	address.Path += path
	address.RawQuery = url.Values{"offset": {strconv.FormatInt(offset, 10)}}.Encode()
	return h.get(ctx, address, http.Header{})
}

type Call struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   io.Reader
	Length int64
}

func (h *HubRequests) Do(ctx context.Context, call Call) (*http.Response, error) {
	address := *h.address
	address.Path += call.Path
	address.RawQuery = call.Query.Encode()
	request, err := http.NewRequestWithContext(ctx, call.Method, address.String(), call.Body)
	if err != nil {
		return nil, err
	}
	if call.Header != nil {
		request.Header = call.Header
	}
	if call.Body != nil {
		request.ContentLength = call.Length
	}
	return h.client.Do(request)
}

func (h *HubRequests) Programs(ctx context.Context) (*http.Response, error) {
	return h.get(ctx, *h.address.JoinPath("/programs"), http.Header{})
}

func (h *HubRequests) Program(ctx context.Context, name, checksum string, offset int64) (*http.Response, error) {
	header := http.Header{}
	if offset > 0 {
		header.Set("Range", fmt.Sprintf("bytes=%d-", offset))
		header.Set("If-Range", strconv.Quote(checksum))
	} else {
		header.Set("Accept-Encoding", "gzip")
	}
	response, err := h.get(ctx, *h.address.JoinPath("/programs", url.PathEscape(name)), header)
	if err != nil {
		return nil, err
	}
	if err := unpack(response); err != nil {
		return nil, errors.Join(fmt.Errorf("unpack %s: %w", name, err), response.Body.Close())
	}
	return response, nil
}

func unpack(response *http.Response) error {
	if response.Header.Get("Content-Encoding") != "gzip" {
		return nil
	}
	reader, err := gzip.NewReader(response.Body)
	if err != nil {
		return err
	}
	response.Body = unpackedBody{Reader: reader, Closer: response.Body}
	return nil
}

type unpackedBody struct {
	io.Reader
	io.Closer
}

func (h *HubRequests) Ready(ctx context.Context) error {
	response, err := h.get(ctx, *h.root.JoinPath("/readyz"), http.Header{})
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

func (h *HubRequests) get(ctx context.Context, address url.URL, header http.Header) (*http.Response, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("ask the hub for a file: %w", err)
	}
	request.Header = header
	response, err := h.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("ask the hub for a file: %w", err)
	}
	return response, nil
}
