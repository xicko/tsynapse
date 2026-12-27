package adb

import (
	"context"
	"net/http"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const noInstalls = "An older version of tsyn runs on %s, which cannot install a build. It has to be updated."

func (s *Service) InstallForAgent(ctx context.Context, deviceID string, file core.PhoneFile) (note string, err error) {
	build, err := file.Open(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = build.Content.Close() }()
	device, err := s.findForAgent(ctx, deviceID)
	if err != nil {
		return "", err
	}
	nodeID, err := s.ready(ctx, device)
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestInstall)
	defer cancel()
	installed, err := s.install(ctx, nodeID, device.serial, build)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return "", core.Problem(http.StatusServiceUnavailable, olderNode, core.TooOld(s.nameOf(ctx, nodeID), "install a build"))
	case err != nil:
		return "", core.NodeError(err)
	default:
		return "", core.InstallProblem(installed.Problem)
	}
}

func (s *Service) install(ctx context.Context, nodeID, serial string, build core.PhoneBuild) (installed nodelink.ADBInstalled, err error) {
	stream, err := s.dependencies.Nodes.Open(ctx, nodeID, nodelink.MethodADBInstall, nodelink.ADBInstall{Serial: serial})
	if err != nil {
		return installed, err
	}
	defer stream.Close()
	if err := nodelink.SendBuild(ctx, stream, build.Content, build.SizeBytes); err != nil {
		return installed, err
	}
	return installed, stream.Result(ctx, &installed)
}
