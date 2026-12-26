package notifications

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	unknownApp       = "unknown"
	siteHint         = "x-kde-origin-name"
	desktopEntryHint = "desktop-entry"
	lowUrgency       = 0
	lowPriority      = "low"
)

var (
	briefHints    = []string{"transient"}
	progressHints = []string{"value", "synchronous", "x-canonical-private-synchronous"}
)

type busReader struct {
	owners map[string]string
	apps   appNames
	now    func() time.Time
}

func (r *busReader) read(message *dbus.Message) (posted, bool) {
	r.follow(message)
	switch {
	case r.reaches(freedesktopService, "Notify", message):
		return r.readFreedesktop(message.Body)
	case r.reaches(gtkService, "AddNotification", message):
		return r.readGTK(message.Body)
	default:
		return posted{}, false
	}
}

func (r *busReader) reaches(service, member string, message *dbus.Message) bool {
	if header(message, dbus.FieldInterface) != service || header(message, dbus.FieldMember) != member {
		return false
	}
	destination := header(message, dbus.FieldDestination)
	return destination == service || (destination != "" && destination == r.owners[service])
}

func (r *busReader) follow(message *dbus.Message) {
	if header(message, dbus.FieldSender) != busName || header(message, dbus.FieldMember) != "NameOwnerChanged" {
		return
	}
	var name, before, after string
	if err := dbus.Store(message.Body, &name, &before, &after); err == nil && slices.Contains(services, name) {
		r.owners[name] = after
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
	if isPassing(hints) {
		return posted{}, false
	}
	post := posted{
		appID:   entryID(textOf(hints[desktopEntryHint])),
		appName: appName,
		title:   title,
		body:    withoutMarkup(text),
		site:    textOf(hints[siteHint]),
		silent:  isUnimportant(hints["urgency"]),
		at:      r.now(),
	}
	if replaced != 0 {
		post.id, post.replaces = strconv.FormatUint(uint64(replaced), 10), true
	}
	return r.named(post).withLeadingSite(), true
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
		appID:  entryID(appID),
		id:     id,
		title:  textOf(content["title"]),
		body:   text,
		silent: textOf(content["priority"]) == lowPriority,
		at:     r.now(),
	}
	return r.named(post).withLeadingSite(), true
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

func isUnimportant(urgency dbus.Variant) bool {
	level, isKnown := urgency.Value().(byte)
	return isKnown && level == lowUrgency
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
