package agenttest

import (
	"io/fs"
	"os"
	"strconv"
	"strings"
)

func IsRunning(process int) bool {
	state, err := fs.ReadFile(os.DirFS("/proc"), strconv.Itoa(process)+"/stat")
	return err == nil && !strings.Contains(string(state), ") Z ")
}
