package agent

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

func codexDistrust(directory string) (string, error) {
	if !utf8.ValidString(directory) {
		return "", errors.New("the name of the folder is not valid text")
	}
	var folders []string
	for folder := filepath.Clean(directory); ; folder = filepath.Dir(folder) {
		folders = append(folders, tomlText(folder)+`={trust_level="untrusted"}`)
		if folder == filepath.Dir(folder) {
			return "projects={" + strings.Join(folders, ",") + "}", nil
		}
	}
}

func tomlText(text string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, character := range text {
		switch {
		case character == '"' || character == '\\':
			quoted.WriteByte('\\')
			quoted.WriteRune(character)
		case unicode.IsControl(character):
			fmt.Fprintf(&quoted, `\u%04X`, character)
		default:
			quoted.WriteRune(character)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}
