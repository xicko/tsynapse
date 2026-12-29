package packages

import "github.com/xicko/tsynapse/server/internal/node/tools"

func sources() []source {
	return []source{winget{program: tools.FindWinget, ask: ask}.source()}
}
