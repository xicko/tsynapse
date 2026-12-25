package adb

import (
	"context"
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	noInstalls    = " runs an older version of tsyn, which cannot install a build. It has to be updated."
	otherProblem  = "The phone did not install the build. It says "
	unknownReason = "The phone did not install the build, and did not say why. Look at its screen, it may ask something."
	forOtherChip  = "The build has no libraries for the processor of this phone. Most phones need arm64-v8a."
	ownerMustLet  = "The phone does not allow installations over ADB. The owner has to allow them in the developer options of the phone."
)

var installProblems = map[string]string{
	"INSTALL_FAILED_UPDATE_INCOMPATIBLE":   "A build of this app that was signed with another key is on the phone. Sign yours with the same key, or ask the owner to uninstall the other one. Its data is lost then.",
	"INSTALL_FAILED_VERSION_DOWNGRADE":     "A newer version of this app is on the phone. Give your build a higher versionCode, or build it debuggable.",
	"INSTALL_FAILED_NO_MATCHING_ABIS":      forOtherChip,
	"INSTALL_FAILED_CPU_ABI_INCOMPATIBLE":  forOtherChip,
	"INSTALL_FAILED_OLDER_SDK":             "The build needs a newer Android than this phone has.",
	"INSTALL_FAILED_INSUFFICIENT_STORAGE":  "The phone has no room for the build. The owner has to make some.",
	"INSTALL_FAILED_USER_RESTRICTED":       ownerMustLet,
	"INSTALL_FAILED_VERIFICATION_FAILURE":  ownerMustLet,
	"INSTALL_FAILED_MISSING_SPLIT":         "This APK is only a part of an app. Build one that has everything.",
	"INSTALL_PARSE_FAILED_NO_CERTIFICATES": "The build is not signed. Sign it, a debug key is enough.",
}

func (s *Service) InstallForAgent(ctx context.Context, deviceID string, build core.PhoneBuild) error {
	device, err := s.findForAgent(ctx, deviceID)
	if err != nil {
		return err
	}
	nodeID, err := s.ready(ctx, device)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, nodelink.LongestInstall)
	defer cancel()
	installed, err := s.install(ctx, nodeID, device.serial, build)
	switch {
	case nodelink.HasCode(err, nodelink.CodeUnknownMethod):
		return core.Problem(http.StatusServiceUnavailable, olderNode, s.nameOf(ctx, nodeID)+noInstalls)
	case err != nil:
		return core.NodeError(err)
	case installed.Problem == "":
		return nil
	case installProblems[installed.Problem] != "":
		return huma.Error409Conflict(installProblems[installed.Problem])
	case installed.Problem == nodelink.UnknownInstallProblem:
		return huma.NewError(http.StatusBadGateway, unknownReason)
	default:
		return huma.NewError(http.StatusBadGateway, otherProblem+installed.Problem+".")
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
