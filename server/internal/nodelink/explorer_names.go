package nodelink

import (
	"encoding/hex"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/filename"
)

const explorerQuote = "‛"

func ShownExplorerName(name string) string {
	if utf8.ValidString(name) && !strings.Contains(name, explorerQuote) {
		return name
	}
	var written strings.Builder
	for len(name) > 0 {
		letter, size := utf8.DecodeRuneInString(name)
		switch {
		case letter == utf8.RuneError && size == 1:
			written.WriteString(explorerQuote + strings.ToUpper(hex.EncodeToString([]byte{name[0]})))
		case strings.HasPrefix(name, explorerQuote):
			written.WriteString(explorerQuote + explorerQuote)
		default:
			written.WriteString(name[:size])
		}
		name = name[size:]
	}
	return written.String()
}

func ExplorerPathOnDisk(path string) (onDisk string, isPath bool) {
	if path == "" {
		return "", true
	}
	if len(path) > LongestExplorerPath || !utf8.ValidString(path) || strings.Contains(path, "\x00") {
		return "", false
	}
	onDisk, isWritten := unquoted(path)
	if !isWritten || !filename.IsFolder(onDisk) || ShownExplorerName(onDisk) != path {
		return "", false
	}
	return onDisk, true
}

func unquoted(path string) (string, bool) {
	var raw strings.Builder
	for {
		before, after, isQuoted := strings.Cut(path, explorerQuote)
		raw.WriteString(before)
		if !isQuoted {
			return raw.String(), true
		}
		if rest, isItself := strings.CutPrefix(after, explorerQuote); isItself {
			raw.WriteString(explorerQuote)
			path = rest
			continue
		}
		if len(after) < 2 {
			return "", false
		}
		letter, err := hex.DecodeString(after[:2])
		if err != nil || letter[0] < utf8.RuneSelf {
			return "", false
		}
		raw.Write(letter)
		path = after[2:]
	}
}

func IsExplorerPath(path string) bool {
	_, isPath := ExplorerPathOnDisk(path)
	return isPath
}

func IsExplorerName(name string) bool {
	return name != "" && len([]rune(name)) <= LongestExplorerName && !strings.Contains(name, "/") && IsExplorerPath(name)
}
