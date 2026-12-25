package filesearch

import (
	"os/exec"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func systemList() list {
	return list{
		source:  nodelink.SourceSpotlight,
		program: "/usr/bin/mdfind",
		begin: func(command *exec.Cmd, words []string) {
			command.Args = append(command.Args, "-0", spotlightQuery(words))
		},
	}
}
