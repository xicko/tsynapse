package lockedpage

import (
	"bytes"
	"mime"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/encoding/unicode"
)

const (
	usualLetters   = "utf-8"
	westernLetters = "windows-1252"
	byteOrder      = "\uFEFF"
	namedWithin    = 1024
)

var nameOfLetters = regexp.MustCompile(`^[0-9A-Za-z][0-9A-Za-z._:-]{0,39}$`)

func lettersOf(content []byte) (written []byte, letters string) {
	if utf8.Valid(content) {
		return bytes.TrimPrefix(content, []byte(byteOrder)), usualLetters
	}
	if bytes.HasPrefix(content, []byte("\xff\xfe")) || bytes.HasPrefix(content, []byte("\xfe\xff")) {
		read, err := unicode.UTF16(unicode.LittleEndian, unicode.ExpectBOM).NewDecoder().Bytes(content)
		if err == nil {
			return read, usualLetters
		}
	}
	start := content[:min(len(content), namedWithin)]
	named := strings.ToLower(namedLetters(start))
	switch {
	case strings.HasPrefix(named, "utf-16"):
		return content, usualLetters
	case nameOfLetters.MatchString(named):
		return content, named
	case isMostlyUsual(start):
		return content, usualLetters
	}
	return content, westernLetters
}

func namedLetters(start []byte) string {
	tokens := html.NewTokenizer(bytes.NewReader(start))
	for tokens.Next() != html.ErrorToken {
		token := tokens.Token()
		if token.Data != "meta" {
			continue
		}
		for _, attribute := range token.Attr {
			if attribute.Key == "charset" {
				return attribute.Val
			}
			if _, told, err := mime.ParseMediaType(attribute.Val); attribute.Key == "content" && err == nil && told["charset"] != "" {
				return told["charset"]
			}
		}
	}
	return ""
}

func isMostlyUsual(start []byte) bool {
	for cut := range utf8.UTFMax {
		if whole := start[:max(0, len(start)-cut)]; utf8.Valid(whole) {
			return utf8.RuneCount(whole) < len(whole)
		}
	}
	return false
}
