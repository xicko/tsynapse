package notifications

import (
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

var noon = time.Date(2030, 5, 1, 12, 0, 0, 0, time.UTC)

func chat(body string) posted {
	return posted{appID: "org.example.Chat", appName: "Chat", title: "Ann", body: body, at: noon}
}

func TestWhatIsLeftOut(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		post    posted
		skipped bool
	}{
		"a message":                             {chat("See you at six"), false},
		"only a title":                          {posted{appID: "app", title: "Ann"}, false},
		"only a body":                           {posted{appID: "app", body: "Hello"}, false},
		"no text":                               {posted{appID: "app", title: " \n", body: "\t"}, true},
		"no app":                                {posted{appID: "  ", title: "Ann"}, true},
		"this app on Linux":                     {posted{appID: "tsynapse", title: "phone: Chat"}, true},
		"this app on Windows":                   {posted{appID: "com.xicko.tsynapse.desktop", title: "phone: Chat"}, true},
		"this app by its name":                  {posted{appID: "{6D809377}/app.exe", appName: "Tsynapse", title: "phone: Chat"}, true},
		"tsync":                                 {posted{appID: "com.squirrel.tsync_electron.tsync-electron", title: "Battery"}, true},
		"ntfy":                                  {posted{appID: "ntfy", title: "phone: Chat"}, true},
		"ntfy as an installed page":             {posted{appID: "chrome-abc-Default", appName: "ntfy web", title: "phone: Chat"}, true},
		"ntfy in a browser":                     {posted{appID: "chromium", title: "phone: Chat", site: "ntfy.example.com"}, true},
		"another page in a browser":             {posted{appID: "chromium", title: "Ann", site: "mail.example.com"}, false},
		"an app that only sounds alike":         {posted{appID: "org.example.Notify", appName: "Tsyncopate", title: "Ann"}, false},
		"a message about this app":              {posted{appID: "org.example.Chat", title: "tsynapse", body: "works"}, false},
		"this app through a linked phone":       {posted{appID: "org.kde.kdeconnect.daemon", title: "tsynapse", body: "laptop: Chat"}, true},
		"this app through GSConnect":            {posted{appID: "org.gnome.Shell.Extensions.GSConnect", title: "tsynapse: laptop"}, true},
		"this app through Phone Link":           {posted{appID: "Microsoft.YourPhone_8wekyb3d8bbwe!App", title: "tsynapse"}, true},
		"another app through a linked phone":    {posted{appID: "kdeconnect", appName: "KDE Connect", title: "Chat", body: "tsynapse"}, false},
		"the start of a download in a browser":  {posted{appID: "chromium", title: "0% - film.mkv"}, true},
		"a mail that starts like a download":    {posted{appID: "mail", title: "50% - only today"}, false},
		"a page that starts like a download":    {posted{appID: "chromium", title: "50% - only today", site: "shop.example.com"}, false},
		"a message with a percentage":           {chat("50% off today"), false},
		"a title that starts with a percentage": {posted{appID: "mail", title: "50% off today"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			executor := newExecutor(nil, nil, nil)
			executor.accept(test.post)
			if skipped := executor.outbox.next() == nil; skipped != test.skipped {
				t.Fatalf("skipped = %v, want %v", skipped, test.skipped)
			}
		})
	}
}

func TestContentFitsTheHub(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("ө", 20_000)
	content := posted{appID: long, appName: long, title: long, body: long, site: long, at: noon.In(time.FixedZone("", 8*3600))}.trimmed().content("linux")
	for name, test := range map[string]struct {
		text  string
		limit int
	}{
		"app": {content.AppID, 255}, "name": {content.AppName, 255}, "title": {content.Title, 1_000},
		"body": {content.Body, 10_000}, "conversation": {content.Conversation, 1_000},
	} {
		if utf8.RuneCountInString(test.text) != test.limit || !strings.HasSuffix(test.text, "…") {
			t.Errorf("the %s has %d characters, want %d", name, utf8.RuneCountInString(test.text), test.limit)
		}
	}
	short := posted{appID: "app", appName: "App", title: "Ann", body: "Hi", site: "chat.example.com", at: noon}.content("windows")
	want := nodelink.MirroredNotification{
		Platform: "windows", AppID: "app", AppName: "App", Title: "Ann", Body: "Hi", Conversation: "chat.example.com", PostedAt: noon,
	}
	if short != want {
		t.Fatalf("content() = %+v, want %+v", short, want)
	}
	if content.PostedAt.Location() != time.UTC || !content.PostedAt.Equal(noon) {
		t.Fatalf("posted at %v, want %v in UTC", content.PostedAt, noon)
	}
}

func TestMarkupBecomesPlainText(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"a < b && c > d":                          "a < b && c > d",
		"1 &lt; 2 &amp;&amp; 3 &gt; 2":            "1 < 2 && 3 > 2",
		"<b>Ann</b>: <i>hello</i> <u>there</u>":   "Ann: hello there",
		`<a href="https://example.com/">Page</a>`: "Page",
		"one<br>two<br/>three":                    "one\ntwo\nthree",
		"<p>one</p><p>two</p>":                    "one\ntwo\n",
		`<img src="file:///x.png" alt="A cat"/>`:  "A cat",
		"<bold> and <address@example.com>":        "<bold> and <address@example.com>",
		"&amp;lt;b&amp;gt;":                       "&lt;b&gt;",
		"&copy 2030 &unknown; &#1257;&#x4e9;":     "&copy 2030 &unknown; өө",
		"code 123456":                             "code 123456",
	} {
		if got := withoutMarkup(text); got != want {
			t.Errorf("withoutMarkup(%q) = %q, want %q", text, got, want)
		}
	}
}

func TestTheSiteBeforeTheTextOfABrowser(t *testing.T) {
	t.Parallel()
	for body, want := range map[string][2]string{
		"chat.example.com\n\nHello":           {"chat.example.com", "Hello"},
		"ntfy.example.com:8443\n\none\n\ntwo": {"ntfy.example.com:8443", "one\n\ntwo"},
		"өдөр.example.com\n\nHello":           {"өдөр.example.com", "Hello"},
		"100.64.0.5:8080\n\nHello":            {"100.64.0.5:8080", "Hello"},
		"hub:8080\n\nHello":                   {"hub:8080", "Hello"},
		"chat.example.com\nHello":             {"", "chat.example.com\nHello"},
		"chat.example.com":                    {"", "chat.example.com"},
		"Hello.\n\nHow are you?":              {"", "Hello.\n\nHow are you?"},
		"see example.com\n\nnow":              {"", "see example.com\n\nnow"},
		"12.50\n\nEUR":                        {"", "12.50\n\nEUR"},
		"10:30\n\nStand up":                   {"", "10:30\n\nStand up"},
	} {
		got := posted{appID: "browser", body: body}.withLeadingSite()
		if got.site != want[0] || got.body != want[1] {
			t.Errorf("%q has the site %q and the text %q, want %q", body, got.site, got.body, want)
		}
		if other := chat(body).withLeadingSite(); other != chat(body) {
			t.Errorf("%q of another app became %+v", body, other)
		}
	}
	known := posted{appID: "browser", site: "chat.example.com", body: "file.example\n\nHello"}
	if got := known.withLeadingSite(); got != known {
		t.Errorf("a site that the desktop names was replaced: %+v", got)
	}
}
