package programs

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const (
	macFile      = "tsynapse-darwin-arm64.app.tar.gz"
	askedByAMac  = "/desktop-updates/darwin/arm64/app"
	earlierBuilt = builtAt - 86_400
)

type released struct {
	version    string
	builtAt    int64
	appVersion string
	programs   []Program
	apps       []ReleasedApp
}

func releaseFrom(t *testing.T, key releasetest.Key, made released) (directory string) {
	t.Helper()
	directory, described := signedReleaseOf(t, made.programs)
	statement := release.Release{Version: made.version, BuiltAt: made.builtAt}
	for _, program := range described.Programs {
		statement.Programs = append(statement.Programs, release.Program(program))
	}
	for index := range made.apps {
		app := &made.apps[index]
		content := contentOf(app.Name)
		app.SHA256, app.SizeBytes = checksumOf(content), int64(len(content))
		if app.OS != release.Android {
			app.Version = made.appVersion
		}
		write(t, filepath.Join(directory, app.Name), content, 0o644)
		statement.Apps = append(statement.Apps, release.App(*app))
	}
	writeManifest(t, directory, manifest{
		Version: made.version, Programs: described.Programs, Apps: made.apps,
		PublicKey: key.Public, Signed: key.Sign(t, statement),
	})
	return directory
}

func fromLinux(t *testing.T, key releasetest.Key) string {
	t.Helper()
	apps := slices.DeleteFunc(everyApp(), func(app ReleasedApp) bool { return app.OS == "darwin" })
	return releaseFrom(t, key, released{version: "2.0.0", builtAt: builtAt, appVersion: "1.358.0", programs: everyProgram(), apps: apps})
}

func fromAMacBefore(t *testing.T, key releasetest.Key) string {
	t.Helper()
	return releaseFrom(t, key, released{version: "1.0.0", builtAt: earlierBuilt, appVersion: "1.357.0", programs: everyProgram(), apps: everyApp()})
}

func TestAHubKeepsTheMacAppOfTheReleaseBefore(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t)
	handler := serveKept(t, fromLinux(t, key), fromAMacBefore(t, key))

	update := get(t, handler, hubHost, askedByAMac)
	coretest.WantStatus(t, update.Code, http.StatusOK)
	want := `{"version":"1.357.0","url":"http://hub.example.ts.net:7420/api/v1/programs/` + macFile + `","signature":"c2lnbmVk","pub_date":"2025-12-23T00:00:00Z","notes":"1.0.0"}`
	if got := strings.TrimSpace(update.Body.String()); got != want {
		t.Fatalf("a Mac is told %s, want %s", got, want)
	}
	content := get(t, handler, hubHost, "/programs/"+macFile)
	coretest.WantStatus(t, content.Code, http.StatusOK)
	if !bytes.Equal(content.Body.Bytes(), contentOf(macFile)) {
		t.Fatal("a Mac gets another file")
	}

	listed := coretest.Decode[ProgramList](t, get(t, handler, hubHost, "/programs").Body.Bytes())
	versions := map[string]string{}
	for _, app := range listed.Apps {
		versions[app.Name] = app.Version
	}
	if listed.Version != "2.0.0" || len(versions) != len(everyApp()) || versions[macFile] != "1.357.0" || versions["tsynapse-linux-amd64.deb"] != "1.358.0" {
		t.Fatalf("listed %+v", listed)
	}
	if script := get(t, handler, hubHost, "/install.sh").Body.String(); !strings.Contains(script, "apps='"+macFile+" arm64 12 "+checksumOf(contentOf(macFile))) {
		t.Fatal("the command for a new Mac does not know the app")
	}
}

func TestAMacAppThatIsAddedLaterIsThereAtOnce(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t)
	kept := t.TempDir()
	handler := serveKept(t, fromLinux(t, key), kept)
	coretest.WantStatus(t, get(t, handler, hubHost, askedByAMac).Code, http.StatusNoContent)

	mac := slices.DeleteFunc(everyApp(), func(app ReleasedApp) bool { return app.OS != "darwin" })
	added := releaseFrom(t, key, released{version: "2.0.0", builtAt: builtAt + 3_600, appVersion: "1.358.60", apps: mac})
	if err := os.CopyFS(kept, os.DirFS(added)); err != nil {
		t.Fatal(err)
	}
	if body := get(t, handler, hubHost, askedByAMac).Body.String(); !strings.Contains(body, `"version":"1.358.60"`) {
		t.Fatalf("a Mac is told %s", body)
	}
}

func TestOnlyAMacAppIsTakenFromTheKeptOnes(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t)
	bare := releaseFrom(t, key, released{version: "2.0.0", builtAt: builtAt, programs: everyProgram()})
	handler := serveKept(t, bare, fromAMacBefore(t, key))
	listed := coretest.Decode[ProgramList](t, get(t, handler, hubHost, "/programs").Body.Bytes())
	if len(listed.Apps) != 1 || listed.Apps[0].Name != macFile {
		t.Fatalf("listed %+v", listed.Apps)
	}
	coretest.WantStatus(t, get(t, handler, hubHost, "/programs/tsynapse-android-arm64.apk").Code, http.StatusNotFound)
	coretest.WantStatus(t, get(t, handler, hubHost, "/desktop-updates/linux/amd64/deb").Code, http.StatusNoContent)
}

func TestAReleaseWithItsOwnMacAppNeedsNoKeptOne(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t)
	own := releaseFrom(t, key, released{version: "2.0.0", builtAt: builtAt, appVersion: "1.358.0", programs: everyProgram(), apps: everyApp()})
	handler := serveKept(t, own, fromAMacBefore(t, key))
	if body := get(t, handler, hubHost, askedByAMac).Body.String(); !strings.Contains(body, `"version":"1.358.0"`) {
		t.Fatalf("a Mac is told %s", body)
	}
}

func TestAKeptMacAppThatCannotBeTrustedLeavesTheRestAlone(t *testing.T) {
	t.Parallel()
	key := releasetest.NewKey(t)
	unsigned, described := signedReleaseOf(t, everyProgram())
	writeManifest(t, unsigned, manifest{Version: described.Version, Programs: described.Programs})
	broken := fromAMacBefore(t, key)
	write(t, filepath.Join(broken, manifestName), []byte("{"), 0o644)
	changed := fromAMacBefore(t, key)
	content, err := os.ReadFile(filepath.Join(changed, manifestName))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(changed, manifestName), bytes.ReplaceAll(content, []byte("1.357.0"), []byte("9.357.0")), 0o644)
	for name, folders := range map[string]struct{ own, kept string }{
		"another key":         {fromLinux(t, key), fromAMacBefore(t, releasetest.NewKey(t))},
		"an unsigned release": {unsigned, fromAMacBefore(t, key)},
		"a broken list":       {fromLinux(t, key), broken},
		"a changed list":      {fromLinux(t, key), changed},
		"no folder":           {fromLinux(t, key), filepath.Join(t.TempDir(), "none")},
	} {
		handler := serveKept(t, folders.own, folders.kept)
		coretest.WantStatus(t, get(t, handler, hubHost, "/programs").Code, http.StatusOK)
		if code := get(t, handler, hubHost, askedByAMac).Code; code != http.StatusNoContent {
			t.Errorf("%s: a Mac gets %d", name, code)
		}
		if code := get(t, handler, hubHost, "/programs/"+macFile).Code; code != http.StatusNotFound {
			t.Errorf("%s: the file is answered with %d", name, code)
		}
	}
}
