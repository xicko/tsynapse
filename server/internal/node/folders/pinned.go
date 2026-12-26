package folders

import (
	"fmt"
	"strings"

	"github.com/xicko/tsynapse/server/internal/release"
)

const (
	newest        = "2.2.0"
	lastForMacOS  = "2.1.3"
	firstOfNewest = 13

	releases = "https://github.com/syncthing/syncthing/releases/download"
)

type pinned struct {
	version       string
	archive       string
	archiveBytes  int64
	archiveSHA256 string
	programBytes  int64
	programSHA256 string
	onlyCallsOut  bool
}

var pins = map[string]pinned{
	"linux/amd64": {
		version: newest, archive: "syncthing-linux-amd64-v2.2.0.tar.gz",
		archiveBytes: 14369964, archiveSHA256: "7482a95771c7ac7adf1b59dd1c471ca11ab54387c35557a209d09a7b363dcda4",
		programBytes: 35364104, programSHA256: "84d811382ba052f7cd124ef87a5350f3f4e245e3e862e695bc80bbb27db2e2eb",
	},
	"linux/arm64": {
		version: newest, archive: "syncthing-linux-arm64-v2.2.0.tar.gz",
		archiveBytes: 13157792, archiveSHA256: "b318c3e4952685cc339587a5039a704e5f6c74fe39dd734b5623306f83ae4a36",
		programBytes: 33040648, programSHA256: "08c65f99147646bf0938b9092216b4624cba4b5d85c35adfc8263728e24d5d77",
	},
	"darwin/amd64": {
		version: newest, archive: "syncthing-macos-amd64-v2.2.0.zip",
		archiveBytes: 15246291, archiveSHA256: "dbeed9ad6030fa4c1fbc8dd4871dd212711846346193e3ba8ff639575f60962f",
		programBytes: 39507136, programSHA256: "564ca27444bbefe3bf42493179866f322845807c519f022ee2b62343d57b34b6",
	},
	"darwin/arm64": {
		version: newest, archive: "syncthing-macos-arm64-v2.2.0.zip",
		archiveBytes: 13683397, archiveSHA256: "03b1a6e64ee32d953d3f4739e6e5134eb8ad6595045a55c1961427e47f3b73c4",
		programBytes: 37231648, programSHA256: "ff0f569eeb6e82a2db779d43db168b55ba3fe9af56e40147426b7519ce0f6f73",
	},
	"windows/amd64": {
		version: newest, archive: "syncthing-windows-amd64-v2.2.0.zip",
		archiveBytes: 14614412, archiveSHA256: "b1d231de3656f3f0160f0cac88c6652da8e568827971a7b418b2c07de3184315",
		programBytes: 36182784, programSHA256: "e844a794eb7698dd2b9e315117cb3bdf90f79bdd8126badb77d6dd0e1a047ce8",
	},
	"windows/arm64": {
		version: newest, archive: "syncthing-windows-arm64-v2.2.0.zip",
		archiveBytes: 13219005, archiveSHA256: "d33583e0184a0fbbd0756985f8c521fb488c0a3edacebc0b54ae1e9d0a3e7647",
		programBytes: 33373952, programSHA256: "1907af2a545544e1ddced47d9ae4e98ac79fc44d51890167298954e614ae0b99",
	},
}

var pinsForOlderMacOS = map[string]pinned{
	"darwin/amd64": {
		version: lastForMacOS, archive: "syncthing-macos-amd64-v2.1.3.zip", onlyCallsOut: true,
		archiveBytes: 12487120, archiveSHA256: "207557c0f708578375be9a286d13078cd709bfccae43d61d004913bb512b10aa",
		programBytes: 30011104, programSHA256: "eb0fdcc0b1e0a6ebf9cb9914e12277ba9dbeaf3bc12c9a42d953abed5199978b",
	},
	"darwin/arm64": {
		version: lastForMacOS, archive: "syncthing-macos-arm64-v2.1.3.zip", onlyCallsOut: true,
		archiveBytes: 11269720, archiveSHA256: "e0f0d8df05bf0118c48c6515214a96bf3a3f11dbd115f56c3c0b52251b3f71aa",
		programBytes: 28260464, programSHA256: "6743a0efbf9d39784c7fe2e925505cd0a839458346444aa28620341e47ba12b8",
	},
}

func pinFor(system release.System) (pinned, error) {
	place := system.OS + "/" + system.Arch
	known := pins
	if system.OS == "darwin" && system.MacOS < firstOfNewest {
		known = pinsForOlderMacOS
	}
	pin, found := known[place]
	if !found {
		return pinned{}, fmt.Errorf("there is no Syncthing for %s on %s", system.OS, system.Arch)
	}
	return pin, nil
}

func (p pinned) address(base string) string {
	return base + "/v" + p.version + "/" + p.archive
}

func (p pinned) isZip() bool {
	return strings.HasSuffix(p.archive, ".zip")
}

func (p pinned) programInside() string {
	folder := strings.TrimSuffix(strings.TrimSuffix(p.archive, ".zip"), ".tar.gz")
	return folder + "/syncthing" + p.ending()
}

func (p pinned) ending() string {
	if strings.Contains(p.archive, "-windows-") {
		return ".exe"
	}
	return ""
}

func (p pinned) file() string {
	return "syncthing-" + p.version + p.ending()
}
