package terminals

import (
	"context"
	"time"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	foldersTimeout = 5 * time.Second
	mostFolders    = 50
)

type TerminalFoldersInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64"`
	Prefix string `query:"prefix" maxLength:"1000" doc:"What was typed so far, for example ~/pro"`
}

type TerminalFolderList struct {
	Items    []string `json:"items" nullable:"false" doc:"Folders that begin like the prefix, written the same way"`
	Complete bool     `json:"complete" doc:"False when there are more, or when the computer is too old to look"`
}

func (s *Service) listFolders(ctx context.Context, input *TerminalFoldersInput) (*core.Output[TerminalFolderList], error) {
	if _, err := ownerOf(ctx); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, foldersTimeout)
	defer cancel()
	var answer nodelink.TerminalFolderList
	err := s.dependencies.Nodes.Call(ctx, input.NodeID, nodelink.MethodTerminalFolders, nodelink.TerminalFolders{Prefix: input.Prefix}, &answer)
	if err != nil && !nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return nil, core.NodeError(err)
	}
	items := append([]string{}, answer.Folders[:min(len(answer.Folders), mostFolders)]...)
	return &core.Output[TerminalFolderList]{Body: TerminalFolderList{Items: items, Complete: answer.Complete}}, nil
}
