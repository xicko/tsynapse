package filename

import (
	"fmt"
	"net/url"
	"strings"
)

func Disposition(kind, name string) string {
	plain := strings.Map(func(character rune) rune {
		if character < ' ' || character > '~' || strings.ContainsRune(`"\/%`, character) {
			return '_'
		}
		return character
	}, name)
	encoded := strings.ReplaceAll(url.QueryEscape(name), "+", "%20")
	return fmt.Sprintf(`%s; filename="%s"; filename*=UTF-8''%s`, kind, plain, encoded)
}
