package packages

import "github.com/xicko/tsynapse/server/internal/nodelink"

const firstStatus = "/var/log/installer/initial-status.gz"

func sources() []source {
	return []source{homebrew(homebrewFolders), apt()}
}

func apt() source {
	return source{manager: nodelink.ManagerAPT, read: debian{ask: ask, firstStatus: firstStatus}.read}
}
