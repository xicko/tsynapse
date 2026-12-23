package files

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	longestName      = 200
	longestPlainName = 100
	longestExtension = 20
	namelessFile     = "file"
	edges            = ". \t"

	lastBasicCharacter = '\uffff'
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
	return cleaned(name, unicode.MaxRune, longestName)
}

func safeNames(name string) []string {
	return slices.Compact([]string{
		safeName(name),
		cleaned(name, lastBasicCharacter, longestName),
		cleaned(name, unicode.MaxASCII, longestPlainName),
	})
}

func cleaned(name string, last rune, limit int) string {
	plain := strings.Map(func(character rune) rune {
		if character > last || isUnsafe(character) {
			return '_'
		}
		return character
	}, name)
	stem, extension := split(strings.Trim(plain, edges))
	if longest := limit - len(extension); len(stem) > longest {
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
	known := unicode.IsGraphic(character) || unicode.In(character, unicode.Cf, unicode.Co)
	return !known || character == utf8.RuneError ||
		strings.ContainsRune(`/\:*?"<>|`, character) || unicode.Is(unicode.Bidi_Control, character)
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
	return labelled(name, strconv.Itoa(number))
}

func labelled(name, label string) string {
	stem, extension := split(name)
	return stem + " (" + label + ")" + extension
}
