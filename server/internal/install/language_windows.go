package install

import (
	"strings"

	"golang.org/x/sys/windows"
)

func languagesHere() string {
	languages, _ := windows.GetUserPreferredUILanguages(windows.MUI_LANGUAGE_NAME)
	return strings.Join(languages, ",")
}
