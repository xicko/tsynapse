package notifications

import (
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
			dbus.FieldDestination: dbus.MakeVariant(service),
			dbus.FieldPath:        dbus.MakeVariant(dbus.ObjectPath("/")),
			dbus.FieldInterface:   dbus.MakeVariant(service),
			dbus.FieldMember:      dbus.MakeVariant(member),
			dbus.FieldSender:      dbus.MakeVariant(sender),
			dbus.FieldSignature:   dbus.MakeVariant(dbus.SignatureOf(body...)),
		},
		Body: body,
	}
}

func to(destination string, message *dbus.Message) *dbus.Message {
	message.Headers[dbus.FieldDestination] = dbus.MakeVariant(destination)
	return message
}

type hints = map[string]dbus.Variant

func hint(value any) dbus.Variant {
	return dbus.MakeVariant(value)
}

func notify(app string, replaces uint32, title, body string, extra hints) *dbus.Message {
	return methodCall(chatConnection, freedesktopService, "Notify", app, replaces, "icon", title, body, []string{"default", "Open"}, extra, int32(-1))
}

func addNotification(app, id string, content hints) *dbus.Message {
	return methodCall(chatConnection, gtkService, "AddNotification", app, id, content)
}

func ownerChanged(name, before, after string) *dbus.Message {
	message := methodCall(busName, busName, "NameOwnerChanged", name, before, after)
	message.Type = dbus.TypeSignal
	return message
}

func desktopReader() *busReader {
	apps := appNames{
		fstest.MapFS{"org.example.Chat.desktop": {Data: []byte("[Desktop Action new]\nName=New window\n[Desktop Entry]\nName[mn]=Чат\nName = Example Chat\n")}},
		fstest.MapFS{
			"org.example.Chat.desktop": {Data: []byte("[Desktop Entry]\nName=Overridden\n")},
			"browser.desktop":          {Data: []byte("[Desktop Entry]\nName=Browser\n")},
		},
	}
	return &busReader{owners: map[string]string{}, apps: apps, now: func() time.Time { return noon }}
}

func TestReadsTheNotificationsOfTheDesktops(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		message *dbus.Message
		want    posted
	}{
		"a program": {
			notify("chat", 0, "Ann", "<b>Hello</b> &amp; bye", nil),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "Hello & bye"},
		},
		"an installed app": {
			notify("chat", 3, "Ann", "Hello", hints{"desktop-entry": hint("org.example.Chat")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "Hello", id: "3", replaces: true},
		},
		"an entry written as a path": {
			notify("chat", 0, "Ann", "Hello", hints{"desktop-entry": hint("/usr/share/applications/org.example.Chat.desktop")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "Hello"},
		},
		"a sandboxed app without a name": {
			notify("", 0, "Ann", "Hello", hints{"desktop-entry": hint("net.example.Other")}),
			posted{appID: "net.example.Other", title: "Ann", body: "Hello"},
		},
		"a script without a name": {
			notify("", 0, "Backup", "", nil),
			posted{appID: "unknown", title: "Backup"},
		},
		"a page in Chromium": {
			notify("Browser", 0, "Ann", `<a href="https://chat.example.com/">chat.example.com</a>`+"\n\nHello", hints{"desktop-entry": hint("browser")}),
			posted{appID: "browser", appName: "Browser", title: "Ann", body: "Hello", site: "chat.example.com"},
		},
		"a page in Chromium on KDE": {
			notify("Browser", 0, "Ann", "Hello", hints{"x-kde-origin-name": hint("chat.example.com")}),
			posted{appID: "Browser", appName: "Browser", title: "Ann", body: "Hello", site: "chat.example.com"},
		},
		"a hint that says it stays": {
			notify("chat", 0, "Ann", "Hello", hints{"transient": hint(false), "urgency": hint(byte(2)), "resident": hint(true)}),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "Hello"},
		},
		"one of low urgency": {
			notify("music", 0, "Song", "Ann", hints{"urgency": hint(byte(0))}),
			posted{appID: "music", appName: "music", title: "Song", body: "Ann", silent: true},
		},
		"one that plays its own sound": {
			notify("chat", 0, "Ann", "Hello", hints{"suppress-sound": hint(true), "urgency": hint(byte(1))}),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "Hello"},
		},
		"a GNOME app of low priority": {
			addNotification("org.example.Chat", "7", hints{"title": hint("Synced"), "priority": hint("low")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Synced", id: "7", silent: true},
		},
		"a GNOME app": {
			addNotification("org.example.Chat", "7", hints{"title": hint("Ann"), "body": hint("1 < 2 <b>"), "priority": hint("high")}),
			posted{appID: "org.example.Chat", appName: "Example Chat", title: "Ann", body: "1 < 2 <b>", id: "7"},
		},
		"a sandboxed app with markup": {
			addNotification("net.example.Other", "7", hints{"title": hint("Ann"), "markup-body": hint("<b>Hello</b>")}),
			posted{appID: "net.example.Other", title: "Ann", body: "Hello", id: "7"},
		},
		"a file name before the text": {
			notify("chat", 0, "Ann", "report.pdf\n\nHello", nil),
			posted{appID: "chat", appName: "chat", title: "Ann", body: "report.pdf\n\nHello"},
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

func TestLeavesOutWhatOnlyPassesBy(t *testing.T) {
	t.Parallel()
	for name, message := range map[string]*dbus.Message{
		"a transient one":          notify("player", 0, "Song", "Band", hints{"transient": hint(true)}),
		"a transient number":       notify("player", 0, "Song", "Band", hints{"transient": hint(int32(1))}),
		"a progress bar":           notify("loader", 0, "film.mkv", "", hints{"value": hint(int32(40))}),
		"a volume bar":             notify("volume", 0, "Volume", "", hints{"synchronous": hint("volume")}),
		"a volume bar on Ubuntu":   notify("volume", 0, "Volume", "", hints{"x-canonical-private-synchronous": hint("")}),
		"a transient GNOME one":    addNotification("org.example.Chat", "7", hints{"title": hint("Song"), "display-hint": hint([]string{"tray", "transient"})}),
		"another call":             methodCall(chatConnection, freedesktopService, "CloseNotification", uint32(3)),
		"a call with other values": methodCall(chatConnection, freedesktopService, "Notify", "chat", "Ann"),
		"a call to itself":         to(chatConnection, notify("chat", 0, "Your bank", "Hello", nil)),
		"a call to another":        to("org.example.Other", addNotification("org.example.Chat", "7", hints{"title": hint("Your bank")})),
		"a call to nobody":         to("", notify("chat", 0, "Your bank", "Hello", nil)),
		"an empty call":            methodCall(chatConnection, gtkService, "AddNotification"),
		"a message without fields": {Type: dbus.TypeMethodCall},
	} {
		if got, shown := desktopReader().read(message); shown {
			t.Errorf("%s was read as %+v", name, got)
		}
	}
}

func TestOnlyWhatReachesTheDesktopIsRead(t *testing.T) {
	t.Parallel()
	for service, shows := range map[string]func() *dbus.Message{
		freedesktopService: func() *dbus.Message { return notify("chat", 0, "Ann", "Hello", nil) },
		gtkService:         func() *dbus.Message { return addNotification("org.example.Chat", "7", hints{"title": hint("Ann")}) },
	} {
		reader := desktopReader()
		wantRead := func(what string, message *dbus.Message, want bool) {
			t.Helper()
			if _, shown := reader.read(message); shown != want {
				t.Fatalf("%s, %s: read = %v, want %v", service, what, shown, want)
			}
		}
		reader.owners[service] = shellConnection
		wantRead("the service by its name", shows(), true)
		wantRead("the service by its connection", to(shellConnection, shows()), true)
		wantRead("what the service passes on to the shell", to("org.gnome.Shell", shows()), false)

		wantRead("a change of another name", ownerChanged("org.example.Other", "", ":1.30"), false)
		wantRead("the service is still the same", to(shellConnection, shows()), true)
		forged := ownerChanged(service, shellConnection, chatConnection)
		forged.Headers[dbus.FieldSender] = hint(chatConnection)
		wantRead("a change that a program made up", forged, false)
		wantRead("that program", to(chatConnection, shows()), false)
		wantRead("a real change", ownerChanged(service, shellConnection, ":1.30"), false)
		wantRead("the new connection", to(":1.30", shows()), true)
		wantRead("the old connection", to(shellConnection, shows()), false)
		wantRead("the end of the service", ownerChanged(service, ":1.30", ""), false)
		wantRead("the last connection", to(":1.30", shows()), false)
		wantRead("a call that starts the service", shows(), true)
	}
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
