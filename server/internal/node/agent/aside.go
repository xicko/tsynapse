package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	asideFolder   = "aside"
	asidePatience = 45 * time.Second
	longestAnswer = 8 << 10
)

var (
	errHasTools   = errors.New("the agent offers tools although it was started without any")
	errUnanswered = errors.New("the agent gave no answer")
	errAsideBusy  = nodelink.Errorf(nodelink.CodeUnavailable, "another question is being answered on this computer")
)

type aside struct {
	program      string
	folder       string
	instructions string
	text         string
}

func (e *Executor) aside(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentAside
	if json.Unmarshal(body, &request) != nil || strings.TrimSpace(request.Text) == "" || strings.TrimSpace(request.Instructions) == "" ||
		len(request.Text)+len(request.Instructions) > nodelink.LongestAside {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the question is not valid")
	}
	provider, program, err := e.providerFor(ctx, request.Provider)
	if err != nil {
		return nil, err
	}
	if !e.answering.TryLock() {
		return nil, errAsideBusy
	}
	defer e.answering.Unlock()
	folder, err := e.emptyFolder()
	if err != nil {
		e.logger.Error("make an empty folder for a question", "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeInternal, "there is no empty folder for the question")
	}
	answer, err := provider.answer(ctx, aside{program: program, folder: folder, instructions: request.Instructions, text: request.Text})
	if err == nil && strings.TrimSpace(answer) == "" {
		err = errUnanswered
	}
	switch {
	case errors.Is(err, errTooOld):
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "this version of %s cannot answer without tools", provider.name())
	case err != nil:
		e.logger.Warn("an agent did not answer a question", "provider", provider.name(), "error", withoutPath(err))
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "%s did not answer", provider.name())
	}
	return nodelink.AgentAsideAnswer{Text: shorten.Bytes(answer, longestAnswer)}, nil
}

func (e *Executor) emptyFolder() (string, error) {
	if e.state == nil {
		return "", errors.New("the folder for agents is not open")
	}
	if err := e.state.RemoveAll(asideFolder); err != nil {
		return "", fmt.Errorf("empty the folder: %w", err)
	}
	if err := e.state.Mkdir(asideFolder, 0o700); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", fmt.Errorf("create the folder: %w", err)
	}
	return filepath.Join(e.stateDirectory, asideFolder), nil
}
