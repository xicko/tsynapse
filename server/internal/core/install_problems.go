package core

import (
	"net/http"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	otherProblem  = "The phone did not install the build. It says "
	unknownReason = "The phone did not install the build, and did not say why. Look at its screen, it may ask something."
	forOtherChip  = "The build has no libraries for the processor of this phone. Most phones need arm64-v8a, a simulated one that of your computer."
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

func InstallProblem(code string) error {
	switch {
	case code == "":
		return nil
	case installProblems[code] != "":
		return huma.Error409Conflict(installProblems[code])
	case code == nodelink.UnknownInstallProblem:
		return huma.NewError(http.StatusBadGateway, unknownReason)
	default:
		return huma.NewError(http.StatusBadGateway, otherProblem+code+".")
	}
}
