//go:build darwin || linux

package agenttest

import (
	"fmt"

	"github.com/xicko/tsynapse/server/internal/node/executabletest"
)

const answersAsGitHub = `#!/bin/sh
cat >/dev/null
cat <<'ANSWER'
%s
ANSWER
exit %d
`

func (c *Computer) GitHub(answer string, code int) {
	c.t.Helper()
	if err := executabletest.WriteFile(c.Program("gh"), fmt.Appendf(nil, answersAsGitHub, answer, code), 0o700); err != nil {
		c.t.Fatal(err)
	}
}
