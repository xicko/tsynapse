package secrecy

import (
	"regexp"
	"strings"
)

var (
	wholeKey = regexp.MustCompile(`-----BEGIN (?:[A-Z0-9]{1,20} ){0,4}PRIVATE KEY(?: BLOCK)?-----(?:[\s\S]*?-----END [A-Z0-9 ]{1,80}-----|[\s0-9A-Za-z+/=:,\\-]*)|PuTTY-User-Key-File-\d[\s\S]*?Private-MAC:\s*\S+`)
	restOfIt = regexp.MustCompile("^[^\\s\"'`,;!?(){}<>\\[\\]]+")
)

func WithoutKeys(text, instead string) (without string, count int) {
	text = wholeKey.ReplaceAllStringFunc(text, func(string) string {
		count++
		return instead
	})
	for index, one := range known.Keys {
		var kept strings.Builder
		end := 0
		for _, match := range keys[index].FindAllStringIndex(text, -1) {
			if match[0] < end {
				continue
			}
			from := match[0]
			if one.Named {
				from += strings.IndexAny(text[from:match[1]], "=:") + 1
			}
			kept.WriteString(text[end:from] + instead)
			end = match[1] + len(restOfIt.FindString(text[match[1]:]))
			count++
		}
		text = kept.String() + text[end:]
	}
	return text, count
}
