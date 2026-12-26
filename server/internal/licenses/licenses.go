package licenses

import (
	_ "embed"
	"strings"

	"github.com/xicko/tsynapse/server/internal/node/adb/look"
	"github.com/xicko/tsynapse/server/internal/node/screen"
)

const widthOfLine = 72

//go:embed licenses.txt
var ofLibraries string

func Text() string {
	line := "\n" + strings.Repeat("-", widthOfLine) + "\n"
	return strings.Join([]string{ofLibraries, screen.License(), look.License()}, line)
}
