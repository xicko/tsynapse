package notifications

import (
	"strconv"
	"testing"
	"testing/fstest"
	"time"

	"github.com/godbus/dbus/v5"
)

const (
	chatConnection  = ":1.20"
	shellConnection = ":1.7"
)

func methodCall(sender, service, member string, body ...any) *dbus.Message {
	return &dbus.Message{
		Type: dbus.TypeMethodCall,
		Headers: map[dbus.HeaderField]dbus.Variant{
			dbus.FieldInterface: dbus.MakeVariant(service),
			dbus.FieldMember:    dbus.MakeVariant(member),
			dbus.FieldSender:    dbus.MakeVariant(sender),
		},
		Body: body,
	}
}

type hints = map[string]dbus.Variant

func hint(value any) dbus.Variant {
	return dbus.MakeVariant(value)
}

func notify(sender, app string, replaces uint32, title, body string, extra hints) *dbus.Message {
	return methodCall(sender, freedesktopService, "Notify", app, replaces, "icon", title, body, []string{"default", "Open"}, extra, int32(-1))
}

func addNotification(app, id string, content hints) *dbus.Message {
	return methodCall(chatConnection, gtkService, "AddNotification", app, id, content)
}

func ownerChanged(name, before, after string) *dbus.Message {
	return methodCall(busName, busName, "NameOwnerChanged", name, before, after)
}

func desktopReader() *busReader {
	apps := appNames{
		fstest.MapFS{"org.example.Chat.desktop": {Data: []byte("[Desktop Action new]\nName=New window\n[Desktop Entry]\nName[mn]=Чат\nName = Example Chat\n")}},
		fstest.MapFS{
			"org.example.Chat.desktop": {Data: []byte("[Desktop Entry]\nName=Overridden\n")},
			"browser.desktop":          {Data: []byte("[Desktop Entry]\nName=Browser\n")},
		},
	}
	return &busReader{apps: apps, now: func() time.Time { return noon }}
}

func TestReadsTheNotificationsOfTheDesktops(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		message *dbus.Message
		want    posted
	}{
		"a program": {
			notify(chatConnection, "chat", 0, "Ann", "<b>Hello</b> &amp; bye", nil),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "Hello & bye"},
		},
		"an installed app": {
			notify(chatConnection, "chat", 3, "Ann", "Hello", hints{"desktop-entry": hint("org.example.Chat")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "Hello", replaces: true},
		},
		"an entry written as a path": {
			notify(chatConnection, "chat", 0, "Ann", "Hello", hints{"desktop-entry": hint("/usr/share/applications/org.example.Chat.desktop")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "Hello"},
		},
		"a sandboxed app without a name": {
			notify(chatConnection, "", 0, "Ann", "Hello", hints{"desktop-entry": hint("net.example.Other")}),
			posted{appID: "net.example.Other", title: "Ann", body: "Hello"},
		},
		"a script without a name": {
			notify(chatConnection, "", 0, "Backup", "", nil),
			posted{appID: "unknown", title: "Backup"},
		},
		"a page in Chromium": {
			notify(chatConnection, "Browser", 0, "Ann", `<a href="https://chat.example.com/">chat.example.com</a>`+"\n\nHello", hints{"desktop-entry": hint("browser")}),
			posted{appID: "browser", appName: "Browser", title: "Ann", body: "Hello", site: "chat.example.com"},
		},
		"a page in Chromium on KDE": {
			notify(chatConnection, "Browser", 0, "Ann", "Hello", hints{"x-kde-origin-name": hint("chat.example.com")}),
			posted{appID: "Browser", appName: "Browser", title: "Ann", body: "Hello", site: "chat.example.com"},
		},
		"a hint that says it stays": {
			notify(chatConnection, "chat", 0, "Ann", "Hello", hints{"transient": hint(false), "urgency": hint(byte(2)), "resident": hint(true)}),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "Hello"},
		},
		"a GNOME app": {
			addNotification("org.example.Chat", "7", hints{"title": hint("Ann"), "body": hint("1 < 2 <b>"), "priority": hint("high")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "1 < 2 <b>"},
		},
		"a sandboxed app with markup": {
			addNotification("net.example.Other", "7", hints{"title": hint("Ann"), "markup-body": hint("<b>Hello</b>")}),
			posted{appID: "net.example.Other", title: "Ann", body: "Hello"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, shown := desktopReader().read(test.message)
			test.want.at = noon
			if !shown || got != test.want {
				t.Fatalf("read() = %+v, %v, want %+v", got, shown, test.want)
			}
		})
	}
}

func TestAGNOMENotificationReplacesTheOneWithTheSameID(t *testing.T) {
	t.Parallel()
	reader := desktopReader()
	for number, test := range []struct {
		app, id  string
		replaces bool
	}{
		{"org.example.Chat", "ann", false},
		{"org.example.Chat", "bob", false},
		{"org.example.Mail", "ann", false},
		{"org.example.Chat", "ann", true},
	} {
		got, _ := reader.read(addNotification(test.app, test.id, hints{"title": hint("Ok")}))
		if got.replaces != test.replaces {
			t.Errorf("notification %d replaces another = %v, want %v", number, got.replaces, test.replaces)
		}
	}
	for number := range 3 * mostRemembered {
		reader.read(addNotification("org.example.Chat", strconv.Itoa(number), nil))
	}
	if len(reader.recent) != mostRemembered {
		t.Fatalf("remembers %d notifications, want %d", len(reader.recent), mostRemembered)
	}
}

func TestLeavesOutWhatOnlyPassesBy(t *testing.T) {
	t.Parallel()
	for name, message := range map[string]*dbus.Message{
		"a transient one":          notify(chatConnection, "player", 0, "Song", "Band", hints{"transient": hint(true)}),
		"a transient number":       notify(chatConnection, "player", 0, "Song", "Band", hints{"transient": hint(int32(1))}),
		"a progress bar":           notify(chatConnection, "loader", 0, "film.mkv", "", hints{"value": hint(int32(40))}),
		"a volume bar":             notify(chatConnection, "volume", 0, "Volume", "", hints{"synchronous": hint("volume")}),
		"a volume bar on Ubuntu":   notify(chatConnection, "volume", 0, "Volume", "", hints{"x-canonical-private-synchronous": hint("")}),
		"a transient GNOME one":    addNotification("org.example.Chat", "7", hints{"title": hint("Song"), "display-hint": hint([]string{"tray", "transient"})}),
		"another call":             methodCall(chatConnection, freedesktopService, "CloseNotification", uint32(3)),
		"a call with other values": methodCall(chatConnection, freedesktopService, "Notify", "chat", "Ann"),
		"an empty call":            methodCall(chatConnection, gtkService, "AddNotification"),
		"a message without fields": {Type: dbus.TypeMethodCall},
	} {
		if got, shown := desktopReader().read(message); shown {
			t.Errorf("%s was read as %+v", name, got)
		}
	}
}

func TestANotificationThatTheDesktopPassesOnIsReadOnce(t *testing.T) {
	t.Parallel()
	reader := desktopReader()
	reader.server = shellConnection
	wantRead := func(what string, message *dbus.Message, want bool) {
		t.Helper()
		if _, shown := reader.read(message); shown != want {
			t.Fatalf("%s: read = %v, want %v", what, shown, want)
		}
	}
	wantRead("the app", notify(chatConnection, "chat", 0, "Ann", "Hello", nil), true)
	wantRead("the server that passes it on", notify(shellConnection, "chat", 0, "Ann", "Hello", nil), false)
	wantRead("the hint of the server", notify(":1.8", "chat", 0, "Ann", "Hello", hints{forwardedHint: hint(chatConnection)}), false)

	wantRead("a change of another name", ownerChanged("org.example.Other", "", ":1.30"), false)
	wantRead("the server is still the same", notify(shellConnection, "chat", 0, "Ann", "Hello", nil), false)
	wantRead("another server", ownerChanged(freedesktopService, shellConnection, ":1.30"), false)
	wantRead("the new server", notify(":1.30", "chat", 0, "Ann", "Hello", nil), false)
	wantRead("the old connection", notify(shellConnection, "chat", 0, "Ann", "Hello", nil), true)
	wantRead("no server", ownerChanged(freedesktopService, ":1.30", ""), false)
	wantRead("a sender without a name", notify("", "chat", 0, "Ann", "Hello", nil), true)
}

func TestTheNameOfAnApp(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", "")
	t.Setenv("XDG_DATA_DIRS", "relative:/nowhere")
	if folders := installedApps(); len(folders) != 2 || folders.nameOf("org.example.Chat") != "" {
		t.Fatalf("installedApps() = %v", folders)
	}
	apps := appNames{fstest.MapFS{"secret.desktop": {Data: []byte("[Desktop Entry]\nName=Outside\n")}}}
	for _, entry := range []string{"../secret", "a/../secret", "", "nothing", "sec\x00ret"} {
		if name := apps.nameOf(entry); name != "" {
			t.Errorf("nameOf(%q) = %q", entry, name)
		}
	}
	for entry, want := range map[string]string{
		"org.example.Chat":         "org.example.Chat",
		"org.example.Chat.desktop": "org.example.Chat",
		"../../etc/passwd":         "passwd",
		"/":                        "",
		"":                         "",
	} {
		if got := entryID(entry); got != want {
			t.Errorf("entryID(%q) = %q, want %q", entry, got, want)
		}
	}
}
