package notifications

import (
	"slices"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	unknownApp       = "unknown"
	forwardedHint    = "x-shell-sender"
	siteHint         = "x-kde-origin-name"
	desktopEntryHint = "desktop-entry"
)

var (
	briefHints    = []string{"transient"}
	progressHints = []string{"value", "synchronous", "x-canonical-private-synchronous"}
)

type gtkKey struct {
	appID string
	id    string
}

type busReader struct {
	server string
	recent []gtkKey
	apps   appNames
	now    func() time.Time
}

func (r *busReader) read(message *dbus.Message) (posted, bool) {
	switch header(message, dbus.FieldInterface) + "." + header(message, dbus.FieldMember) {
	case busName + ".NameOwnerChanged":
		r.follow(message)
	case freedesktopService + ".Notify":
		if r.server == "" || header(message, dbus.FieldSender) != r.server {
			return r.readFreedesktop(message.Body)
		}
	case gtkService + ".AddNotification":
		return r.readGTK(message.Body)
	}
	return posted{}, false
}

func (r *busReader) follow(message *dbus.Message) {
	var name, before, after string
	if err := dbus.Store(message.Body, &name, &before, &after); err == nil && name == freedesktopService {
		r.server = after
	}
}

func (r *busReader) readFreedesktop(body []any) (posted, bool) {
	var (
		appName, icon, title, text string
		replaced                   uint32
		actions                    []string
		hints                      map[string]dbus.Variant
		timeout                    int32
	)
	if err := dbus.Store(body, &appName, &replaced, &icon, &title, &text, &actions, &hints, &timeout); err != nil {
		return posted{}, false
	}
	if _, forwarded := hints[forwardedHint]; forwarded || isPassing(hints) {
		return posted{}, false
	}
	post := posted{
		appID:    entryID(textOf(hints[desktopEntryHint])),
		appName:  appName,
		title:    title,
		body:     withoutMarkup(text),
		site:     textOf(hints[siteHint]),
		replaces: replaced != 0,
		at:       r.now(),
	}
	if post.site == "" {
		post.site, post.body = splitLeadingSite(post.body)
	}
	return r.named(post), true
}

func (r *busReader) readGTK(body []any) (posted, bool) {
	var (
		appID, id string
		content   map[string]dbus.Variant
	)
	if err := dbus.Store(body, &appID, &id, &content); err != nil {
		return posted{}, false
	}
	if places, _ := content["display-hint"].Value().([]string); slices.Contains(places, "transient") {
		return posted{}, false
	}
	text := textOf(content["body"])
	if text == "" {
		text = withoutMarkup(textOf(content["markup-body"]))
	}
	post := posted{
		appID:    entryID(appID),
		title:    textOf(content["title"]),
		replaces: r.wasShown(gtkKey{appID: appID, id: id}),
		at:       r.now(),
	}
	post.site, post.body = splitLeadingSite(text)
	return r.named(post), true
}

func (r *busReader) wasShown(key gtkKey) bool {
	known := slices.Contains(r.recent, key)
	if !known {
		r.recent = append(r.recent, key)
	}
	if len(r.recent) > mostRemembered {
		r.recent = slices.Delete(r.recent, 0, len(r.recent)-mostRemembered)
	}
	return known
}

func (r *busReader) named(post posted) posted {
	if name := r.apps.nameOf(post.appID); name != "" {
		post.appName = name
	}
	if post.appID == "" {
		post.appID = post.appName
	}
	if strings.TrimSpace(post.appID) == "" {
		post.appID = unknownApp
	}
	return post
}

func isPassing(hints map[string]dbus.Variant) bool {
	for _, name := range briefHints {
		if isSet(hints[name]) {
			return true
		}
	}
	for _, name := range progressHints {
		if _, found := hints[name]; found {
			return true
		}
	}
	return false
}

func isSet(hint dbus.Variant) bool {
	switch value := hint.Value().(type) {
	case bool:
		return value
	case byte:
		return value != 0
	case int32:
		return value != 0
	case uint32:
		return value != 0
	default:
		return false
	}
}

func textOf(hint dbus.Variant) string {
	text, _ := hint.Value().(string)
	return text
}
