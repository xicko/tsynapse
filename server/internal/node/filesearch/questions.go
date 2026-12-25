package filesearch

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

const mostFromIndex = 1_000

func globsFor(words []string) []string {
	escape := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `[`, `\[`, `]`, `\]`)
	globs := make([]string, 0, len(words))
	for _, word := range words {
		if escaped := escape.Replace(word); escaped != word {
			word = "*" + escaped + "*"
		}
		globs = append(globs, word)
	}
	return globs
}

func spotlightQuery(words []string) string {
	escape := strings.NewReplacer(`\`, `\\`, `*`, `\*`, `?`, `\?`, `"`, `\"`, `'`, `\'`)
	parts := make([]string, 0, len(words))
	for _, word := range words {
		parts = append(parts, `kMDItemFSName == "*`+escape.Replace(word)+`*"cd`)
	}
	return strings.Join(parts, " && ")
}

func windowsQueries(words []string) []string {
	quoted := strings.NewReplacer(`'`, `''`)
	escaped := strings.NewReplacer(`[`, `[[]`, `%`, `[%]`, `_`, `[_]`, `'`, `''`)
	var begins, contains []string
	for _, word := range words {
		if !strings.Contains(word, `"`) && strings.ContainsFunc(word, isLetterOrDigit) {
			begins = append(begins, `CONTAINS(System.FileName, '"`+quoted.Replace(word)+`*"')`)
		}
		contains = append(contains, "System.FileName LIKE '%"+escaped.Replace(word)+"%'")
	}
	queries := []string{windowsQuery(contains)}
	if len(begins) > 0 {
		queries = slices.Insert(queries, 0, windowsQuery(begins))
	}
	return queries
}

func windowsQuery(conditions []string) string {
	return fmt.Sprintf("SELECT TOP %d System.ItemUrl FROM SYSTEMINDEX WHERE scope='file:' AND %s ORDER BY System.DateModified DESC", mostFromIndex, strings.Join(conditions, " AND "))
}

func isLetterOrDigit(letter rune) bool {
	return unicode.IsLetter(letter) || unicode.IsDigit(letter)
}

func windowsPath(address string) (string, bool) {
	place, isFile := strings.CutPrefix(address, "file:")
	place = strings.TrimPrefix(place, "///")
	return strings.ReplaceAll(place, "/", `\`), isFile && place != ""
}
