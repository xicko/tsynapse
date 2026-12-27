package agent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"

	"github.com/xicko/tsynapse/server/internal/node/agent/crew"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const sentName = "page.html"

var errOnePage = nodelink.Errorf(nodelink.CodeInvalid, "give either the path of a page or its HTML")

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
	content, path, err := pageFiles.read(folders, wanted.Address)
	if wanted.Seal != "" && errors.Is(err, errPageElsewhere) {
		path = wanted.Path
		content, err = e.readSealed(wanted)
	}
	if away != nil && (errors.Is(err, errPageElsewhere) || errors.Is(err, errPageGone)) {
		return nil, away
	}
	if err != nil {
		return nil, err
	}
	sum := sha256.Sum256(content)
	if hex.EncodeToString(sum[:]) == wanted.Known {
		return nodelink.AgentPageFound{Unchanged: true, Path: path}, nil
	}
	id, err := e.upload.send(ctx, sentName, content)
	if err != nil {
		e.logger.Warn("a page did not reach the hub", "error", err)
		return nil, errNotSent
	}
	return nodelink.AgentPageFound{AttachmentID: id, Path: path}, nil
}

func (s *session) showPage(ctx context.Context, asked crew.PageAsk) (nodelink.AgentCrewAnswer, error) {
	content, path, err := s.pageMeant(asked)
	if err != nil {
		return refused(err)
	}
	id, err := s.upload.send(ctx, sentName, content)
	if err != nil {
		s.logger.Warn("a page did not reach the hub", "session", s.id, "error", err)
		return refused(errNotSent)
	}
	return s.askHub(ctx, nodelink.ShowPage, nodelink.AgentPageShown{Title: asked.Title, AttachmentID: id, Path: path})
}

func (s *session) pageMeant(asked crew.PageAsk) (content []byte, path string, err error) {
	if (asked.Path == "") == (asked.HTML == "") || len(asked.Path) > addressLimit {
		return nil, "", errOnePage
	}
	if asked.HTML != "" {
		return []byte(asked.HTML), "", checkPage([]byte(asked.HTML))
	}
	return pageFiles.read(append([]string{s.directory}, s.pageShelves()...), asked.Path)
}
