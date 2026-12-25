package agents

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func (s *Service) OpenBuild(ctx context.Context, sessionID uuid.UUID, file string) (core.PhoneBuild, error) {
	session, err := s.find(ctx, sessionID)
	if err != nil {
		return core.PhoneBuild{}, err
	}
	stream, err := s.nodes.Open(ctx, session.NodeID, nodelink.MethodAgentReadBuild, nodelink.AgentBuildAsk{SessionID: session.ID.String(), Run: session.Run, File: file})
	if err != nil {
		return core.PhoneBuild{}, core.NodeError(err)
	}
	build, err := nodelink.ReceiveBuild(ctx, stream)
	if err != nil {
		stream.Close()
		return core.PhoneBuild{}, whyNoBuild(err)
	}
	return core.PhoneBuild{SizeBytes: build.Size, Content: build}, nil
}

func whyNoBuild(err error) error {
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return huma.NewError(http.StatusServiceUnavailable, "your computer runs an older version of tsyn, which cannot send a build. It has to be updated")
	}
	return core.NodeError(err)
}
