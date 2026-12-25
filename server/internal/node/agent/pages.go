package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	sentName        = "page.html"
	sendingPatience = time.Minute
	receiptLimit    = 64 << 10
)

var (
	errOnePage     = nodelink.Errorf(nodelink.CodeInvalid, "give either the path of a page or its HTML")
	errPageNotSent = nodelink.Errorf(nodelink.CodeUnavailable, "the hub did not take the page, try again in a moment")
)

type uploader func(ctx context.Context, name string, content []byte) (*http.Response, error)

func (u uploader) page(ctx context.Context, content []byte) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, sendingPatience)
	defer cancel()
	response, err := u(ctx, sentName, content)
	if err != nil {
		return "", errors.Join(errPageNotSent, err)
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != http.StatusCreated {
		return "", fmt.Errorf("%w: the hub answered with %d", errPageNotSent, response.StatusCode)
	}
	var stored struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, receiptLimit)).Decode(&stored); err != nil || !isPlainID(stored.ID) {
		return "", errors.Join(errPageNotSent, err)
	}
	return stored.ID, nil
}

func (e *Executor) page(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var wanted nodelink.AgentPageWanted
	if err := json.Unmarshal(body, &wanted); err != nil || wanted.Address == "" || len(wanted.Address) > addressLimit {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the address of the page is not valid")
	}
	folders := e.pageShelves()
	directory, away := e.openDirectory(wanted.Directory)
	if away == nil {
		folders = append([]string{directory}, folders...)
	}
	content, err := readPage(folders, wanted.Address)
	if away != nil && (errors.Is(err, errPageElsewhere) || errors.Is(err, errPageGone)) {
		return nil, away
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) == wanted.Known {
		return nodelink.AgentPageFound{Unchanged: true}, nil
	}
	id, err := e.upload.page(ctx, content)
	if err != nil {
		e.logger.Warn("a page did not reach the hub", "error", err)
		return nil, errPageNotSent
	}
	return nodelink.AgentPageFound{AttachmentID: id}, nil
}

func (s *session) showPage(ctx context.Context, asked crew.PageAsk) (nodelink.AgentCrewAnswer, error) {
	content, err := s.pageMeant(asked)
	if err != nil {
		return refusedPage(err)
	}
	id, err := s.upload.page(ctx, content)
	if err != nil {
		s.logger.Warn("a page did not reach the hub", "session", s.id, "error", err)
		return refusedPage(errPageNotSent)
	}
	return s.askHub(ctx, nodelink.ShowPage, nodelink.AgentPageShown{Title: asked.Title, AttachmentID: id})
}

func (s *session) pageMeant(asked crew.PageAsk) ([]byte, error) {
	if (asked.Path == "") == (asked.HTML == "") || len(asked.Path) > addressLimit {
		return nil, errOnePage
	}
	if asked.HTML != "" {
		return []byte(asked.HTML), checkPage([]byte(asked.HTML))
	}
	return readPage(append([]string{s.directory}, s.pageShelves()...), asked.Path)
}

func refusedPage(err error) (nodelink.AgentCrewAnswer, error) {
	var refused *nodelink.Error
	if errors.As(err, &refused) {
		return nodelink.AgentCrewAnswer{Text: refused.Message, Failed: true}, nil
	}
	return nodelink.AgentCrewAnswer{}, err
}
