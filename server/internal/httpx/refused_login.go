package httpx

import (
	_ "embed"
	"fmt"
	"html"
	"io"
	"net/http"
	"strings"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/httperror"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/wording"
)

const (
	shellRefusal = "#!/bin/sh\n" +
		"case \"${LC_ALL:-${LC_MESSAGES:-${LANG:-}}}\" in\n  mn*) said=%s ;;\n  *) said=%s ;;\nesac\n" +
		"printf 'tsynapse: %%s\\n' \"$said\" >&2\nexit 1\n"
	powerShellRefusal = "if ((Get-UICulture).Name -like 'mn*') { $said = %s } else { $said = %s }\nthrow \"tsynapse: $said\"\n"
)

var (
	//go:embed refused_login.html
	refusedLoginPage string

	refusedLogin = wording.Say("This login may not use the hub")
	refusedTag   = wording.Say("This device may not use the hub")
	wrongLogin   = wording.Say("If it is the wrong account, switch to the right one in Tailscale here.")
	rightLogin   = wording.Say("If it is the right one, add it to TSYN_ALLOWED_LOGINS in ~/tsynapse/hub.env on the computer of the hub, and run ~/tsynapse/hub.sh start there.")
	rightTag     = wording.Say("To allow it, add its tag to TSYN_ALLOWED_TAGS in ~/tsynapse/hub.env on the computer of the hub, and run ~/tsynapse/hub.sh start there.")
	tryAgain     = wording.Say("Try again")

	inShell      = strings.NewReplacer("'", `'\''`)
	inPowerShell = strings.NewReplacer("'", "''", "\u2018", "\u2018\u2018", "\u2019", "\u2019\u2019", "\u201a", "\u201a\u201a", "\u201b", "\u201b\u201b")
)

type refusal struct {
	title, why wording.Text
	ways       []wording.Text
}

func refusalOf(caller identity.Caller) refusal {
	if len(caller.Tags) > 0 {
		return refusal{refusedTag, wording.Say("This device joined Tailscale with a tag, and the hub does not allow it."), []wording.Text{rightTag}}
	}
	why := wording.Say("This device is logged in to Tailscale as %s, and the hub does not allow this login.", caller.Login)
	return refusal{refusedLogin, why, []wording.Text{wrongLogin, rightLogin}}
}

func (r refusal) in(spoken wording.Language) string {
	said := []string{r.why.In(spoken)}
	for _, way := range r.ways {
		said = append(said, way.In(spoken))
	}
	return strings.Join(said, " ")
}

func (r refusal) page(reader wording.Language) string {
	var said strings.Builder
	for _, text := range append([]wording.Text{r.why}, r.ways...) {
		said.WriteString("<p>" + html.EscapeString(text.In(reader)) + "</p>\n")
	}
	return strings.NewReplacer(
		"{{language}}", reader.Tag(), "{{title}}", html.EscapeString(r.title.In(reader)), "{{said}}", said.String(), "{{again}}", html.EscapeString(tryAgain.In(reader)),
	).Replace(refusedLoginPage)
}

func refuseLogin(response http.ResponseWriter, request *http.Request, caller identity.Caller) {
	refused, reader := refusalOf(caller), wording.Nearest(request.Header.Get("Accept-Language"))
	header := response.Header()
	header.Set("Cache-Control", "no-store")
	header.Set("X-Content-Type-Options", "nosniff")
	header.Add("Vary", "Accept, Accept-Language")
	isRead := request.Method == http.MethodGet
	switch {
	case isRead && request.URL.Path == BasePath+"/install.sh":
		sendScript(response, "text/x-shellscript", shellRefusal, inShell, refused)
	case isRead && request.URL.Path == BasePath+"/install.ps1":
		sendScript(response, "text/plain", powerShellRefusal, inPowerShell, refused)
	case isRead && strings.Contains(request.Header.Get("Accept"), "text/html"):
		header.Set("Content-Type", "text/html; charset=utf-8")
		header.Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
		response.WriteHeader(http.StatusForbidden)
		_, _ = io.WriteString(response, refused.page(reader))
	default:
		httperror.WriteAs(response, core.ProblemType(core.LoginRefused), http.StatusForbidden, refused.why.In(reader))
	}
}

func sendScript(response http.ResponseWriter, mediaType, script string, quote *strings.Replacer, refused refusal) {
	response.Header().Set("Content-Type", mediaType+"; charset=utf-8")
	quoted := func(spoken wording.Language) string { return "'" + quote.Replace(refused.in(spoken)) + "'" }
	_, _ = fmt.Fprintf(response, script, quoted(wording.Mongolian), quoted(wording.English))
}
