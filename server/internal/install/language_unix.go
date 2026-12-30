//go:build unix

package install

import (
	"cmp"
	"os"
	"strings"
)

func languagesHere() string {
	named := cmp.Or(os.Getenv("LC_ALL"), os.Getenv("LC_MESSAGES"), os.Getenv("LANG"))
	language, _, _ := strings.Cut(named, ".")
	return language
}
