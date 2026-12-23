package files

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	longestName      = 200
	longestExtension = 20
	namelessFile     = "file"
	edges            = ". \t"
)

var reservedNames = reservedOnWindows()

func reservedOnWindows() []string {
	names := []string{"CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$"}
	for _, digit := range "0123456789¹²³" {
		names = append(names, "COM"+string(digit), "LPT"+string(digit))
	}
	return names
}

func safeName(name string) string {
	plain := strings.Map(func(character rune) rune {
		if isUnsafe(character) {
			return '_'
		}
		return character
	}, name)
	stem, extension := split(strings.Trim(plain, edges))
	if longest := longestName - len(extension); len(stem) > longest {
		stem = strings.TrimRight(cut(stem, longest), edges)
	}
	if stem == "" {
		stem = namelessFile
	}
	if isReserved(stem) {
		stem = "_" + stem
	}
	return stem + extension
}

func isUnsafe(character rune) bool {
	return character == utf8.RuneError ||
		strings.ContainsRune(`/\:*?"<>|`, character) ||
		unicode.In(character, unicode.Cc, unicode.Zl, unicode.Zp, unicode.Bidi_Control)
}

func isReserved(stem string) bool {
	device, _, _ := strings.Cut(stem, ".")
	device = strings.ToUpper(strings.TrimRight(device, edges))
	return slices.Contains(reservedNames, device)
}

func split(name string) (stem, extension string) {
	extension = filepath.Ext(name)
	if len(extension) < 2 || len(extension) == len(name) || len(extension) > longestExtension {
		return name, ""
	}
	return strings.TrimSuffix(name, extension), extension
}

func cut(text string, limit int) string {
	for limit > 0 && !utf8.RuneStart(text[limit]) {
		limit--
	}
	return text[:limit]
}

func numbered(name string, number int) string {
	if number == 1 {
		return name
	}
	stem, extension := split(name)
	return fmt.Sprintf("%s (%d)%s", stem, number, extension)
}
