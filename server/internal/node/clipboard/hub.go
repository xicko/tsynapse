package clipboard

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
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/secrecy"
)

const (
	LongestText = 100 << 10

	patience        = 20 * time.Second
	picturePatience = time.Minute
	largestAnswer   = 1 << 20
	offProblem      = "urn:tsynapse:clipboard-off"
	heldProblem     = "urn:tsynapse:clip-held"
	noneProblem     = "urn:tsynapse:no-clip"
)

var (
	ErrOff     = errors.New("the shared clipboard is off. Turn it on in the app, under Copied")
	ErrNothing = errors.New("nothing was copied in the last day")
	ErrTooLong = errors.New("only a text of up to 100 KB can be shared. \"tsyn send\" takes files of any size")
	ErrBlank   = errors.New("there is no text to share")
	ErrAway    = errors.New("reach the hub")
	errOldHub  = errors.New("this hub is too old to share a clipboard. Update it")
)

type HeldError struct {
	Kind secrecy.Kind
}

func (e HeldError) Error() string {
	switch e.Kind {
	case secrecy.Code:
		return "this looks like a one-time code"
	case secrecy.Key:
		return "this looks like a key"
	default:
		return "this looks like a password"
	}
}

type Clip struct {
	ID        string    `json:"id"`
	DeviceID  string    `json:"deviceId"`
	Device    string    `json:"deviceName"`
	Text      string    `json:"text"`
	Sensitive bool      `json:"sensitive"`
	CopiedAt  time.Time `json:"copiedAt"`
	ExpiresAt time.Time `json:"expiresAt"`
	Picture   *struct{} `json:"picture"`
}

type Hub struct {
	requests *node.HubRequests
}

func NewHub(settings config.Node) (*Hub, error) {
	requests, err := node.NewHubRequests(settings)
	if err != nil {
		return nil, err
	}
	return &Hub{requests: requests}, nil
}

func check(text string, sensitive bool) error {
	switch {
	case strings.TrimSpace(text) == "":
		return ErrBlank
	case len(text) > LongestText:
		return ErrTooLong
	case sensitive:
		return nil
	}
	if kind := secrecy.Guess(text); kind != secrecy.Nothing {
		return HeldError{Kind: kind}
	}
	return nil
}

func (h *Hub) Share(ctx context.Context, text string, sensitive bool) error {
	if err := check(text, sensitive); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	body, err := json.Marshal(map[string]any{"text": strings.ToValidUTF8(text, string(utf8.RuneError)), "sensitive": sensitive})
	if err != nil {
		return fmt.Errorf("write what was copied: %w", err)
	}
	return h.send(ctx, "/clips", "application/json", body)
}

func (h *Hub) SharePicture(ctx context.Context, content []byte) error {
	ctx, cancel := context.WithTimeout(ctx, picturePatience)
	defer cancel()
	return h.send(ctx, "/clips/pictures", "application/octet-stream", content)
}

func (h *Hub) send(ctx context.Context, path, mediaType string, body []byte) error {
	header := http.Header{"Content-Type": {mediaType}, "Idempotency-Key": {uuid.NewString()}}
	_, err := h.ask(ctx, node.Call{Method: http.MethodPost, Path: path, Header: header, Body: bytes.NewReader(body), Length: int64(len(body))}, http.StatusCreated, largestAnswer)
	return err
}

func (h *Hub) Picture(ctx context.Context, id string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, picturePatience)
	defer cancel()
	return h.ask(ctx, node.Call{Method: http.MethodGet, Path: "/clips/" + url.PathEscape(id) + "/picture"}, http.StatusOK, nodelink.PictureLimit)
}

func (h *Hub) Latest(ctx context.Context, withPictures bool) (Clip, error) {
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	query := url.Values{}
	if withPictures {
		query.Set("pictures", "true")
	}
	answer, err := h.ask(ctx, node.Call{Method: http.MethodGet, Path: "/clips/latest", Query: query}, http.StatusOK, largestAnswer)
	if err != nil {
		return Clip{}, err
	}
	var latest Clip
	if json.Unmarshal(answer, &latest) != nil {
		return Clip{}, errors.New("the answer of the hub cannot be read")
	}
	return latest, nil
}

func (h *Hub) ask(ctx context.Context, call node.Call, wanted int, largest int64) (answer []byte, err error) {
	response, err := h.requests.Do(ctx, call)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrAway, err)
	}
	defer func() { err = errors.Join(err, response.Body.Close()) }()
	answer, err = io.ReadAll(io.LimitReader(response.Body, largest))
	if err != nil {
		return nil, fmt.Errorf("%w: read its answer: %w", ErrAway, err)
	}
	if response.StatusCode == wanted {
		return answer, nil
	}
	return nil, problemIn(response.StatusCode, answer)
}

func problemIn(status int, answer []byte) error {
	var problem struct {
		Type   string `json:"type"`
		Detail string `json:"detail"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	isProblem := json.Unmarshal(answer, &problem) == nil && problem.Detail != ""
	switch {
	case isProblem && problem.Type == offProblem:
		return ErrOff
	case isProblem && problem.Type == heldProblem && len(problem.Errors) > 0:
		return HeldError{Kind: secrecy.Kind(problem.Errors[0].Message)}
	case isProblem && problem.Type == noneProblem:
		return ErrNothing
	case status == http.StatusNotFound || status == http.StatusMethodNotAllowed:
		return errOldHub
	case isProblem:
		return fmt.Errorf("the hub answers: %s", problem.Detail)
	default:
		return fmt.Errorf("the hub answered with %d", status)
	}
}
