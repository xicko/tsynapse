package notifications

import (
	"cmp"
	"strings"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/secrecy"
)

func loginCodeIn(title, body string) string {
	if strings.ContainsFunc(title, unicode.IsNumber) {
		return cmp.Or(secrecy.LoginCode(body), secrecy.LoginCode(title))
	}
	return secrecy.LoginCode(title + "\n" + body)
}
