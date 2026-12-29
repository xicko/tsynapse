package filename

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/shorten"
)

const (
	longestName      = 200
	longestPlainName = 100
	longestExtension = 20
	namelessFile     = "file"
	edges            = ". \t"
	separator        = "/"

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

func Safe(name string) string {
	return cleaned(name, unicode.MaxRune, longestName)
}

func Candidates(name string) []string {
	return slices.Compact([]string{
		Safe(name),
		cleaned(name, lastBasicCharacter, longestName),
		cleaned(name, unicode.MaxASCII, longestPlainName),
	})
}

func Folder(path string) []string {
	parts := strings.Split(path, separator)
	for index, part := range parts {
		parts[index] = Safe(part)
	}
	return parts
}

func IsFolder(path string) bool {
	for part := range strings.SplitSeq(path, separator) {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return true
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
		stem = strings.TrimRight(shorten.Bytes(stem, longest), edges)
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

func SuitsWindows(name string) bool {
	return !strings.ContainsAny(name, `/\:*?"<>|`) && !strings.ContainsFunc(name, func(character rune) bool { return character < ' ' }) &&
		!strings.HasSuffix(name, ".") && !strings.HasSuffix(name, " ") && !isReserved(name)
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

func Numbered(name string, number int) string {
	if number == 1 {
		return name
	}
	return Labelled(name, strconv.Itoa(number))
}

func NumberedFolder(name string, number int) string {
	if number == 1 {
		return name
	}
	return name + " (" + strconv.Itoa(number) + ")"
}

func Labelled(name, label string) string {
	stem, extension := split(name)
	return stem + " (" + label + ")" + extension
}
