package filesearch

import (
	"fmt"
	"strings"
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

func windowsQuery(words []string) string {
	escape := strings.NewReplacer(`[`, `[[]`, `%`, `[%]`, `_`, `[_]`, `'`, `''`)
	var query strings.Builder
	fmt.Fprintf(&query, "SELECT TOP %d System.ItemUrl FROM SYSTEMINDEX WHERE scope='file:'", mostFromIndex)
	for _, word := range words {
		query.WriteString(" AND System.FileName LIKE '%" + escape.Replace(word) + "%'")
	}
	query.WriteString(" ORDER BY System.DateModified DESC")
	return query.String()
}

func windowsPath(address string) (string, bool) {
	place, isFile := strings.CutPrefix(address, "file:")
	place = strings.TrimPrefix(place, "///")
	return strings.ReplaceAll(place, "/", `\`), isFile && place != ""
}
