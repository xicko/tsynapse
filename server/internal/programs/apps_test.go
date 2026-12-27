package programs

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/config"
	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/core/coretest"
	"github.com/xicko/tsynapse/server/internal/httpx"
	"github.com/xicko/tsynapse/server/internal/release"
	"github.com/xicko/tsynapse/server/internal/release/releasetest"
)

const builtAt = 1_766_534_400

func everyApp() []ReleasedApp {
	return []ReleasedApp{
		{Name: "tsynapse-android-arm64.apk", OS: "android", Arch: "arm64", Bundle: "apk", VersionCode: 515_040, Certificate: strings.Repeat("c", 64)},
		{Name: "tsynapse-darwin-arm64.app.tar.gz", OS: "darwin", Arch: "arm64", Bundle: "app", Version: "1.357.960", MinimumSystem: "12.0", Signature: "c2lnbmVk"},
		{Name: "tsynapse-linux-amd64.deb", OS: "linux", Arch: "amd64", Bundle: "deb", Version: "1.357.960", Signature: "c2lnbmVk"},
	}
}

func releaseWithApps(t *testing.T, apps []ReleasedApp) (directory string, described manifest) {
	t.Helper()
	directory, described = signedReleaseOf(t, everyProgram())
	statement := release.Release{Version: described.Version, BuiltAt: builtAt}
	for _, program := range described.Programs {
		statement.Programs = append(statement.Programs, release.Program(program))
	}
	for index := range apps {
		content := contentOf(apps[index].Name)
		sum := sha256.Sum256(content)
		apps[index].SHA256, apps[index].SizeBytes = hex.EncodeToString(sum[:]), int64(len(content))
		write(t, filepath.Join(directory, apps[index].Name), content, 0o644)
		statement.Apps = append(statement.Apps, release.App(apps[index]))
	}
	key := releasetest.NewKey(t)
	described.Apps, described.PublicKey, described.Signed = apps, key.Public, key.Sign(t, statement)
	writeManifest(t, directory, described)
	return directory, described
}

func TestTheHubKnowsItsAndroidApp(t *testing.T) {
	t.Parallel()
	directory, described := releaseWithApps(t, everyApp())
	for _, one := range []struct {
		directory, version string
		code               int64
	}{{directory, described.Version, 515_040}, {"", "", 0}} {
		service := New(core.Dependencies{Config: config.Hub{ProgramsDir: one.directory}})
		if version, code := service.AndroidApp(); version != one.version || code != one.code {
			t.Errorf("the hub gives out %q with %d, want %q with %d", version, code, one.version, one.code)
		}
	}
}

func TestTheAppsGoTheSameWayAsThePrograms(t *testing.T) {
	t.Parallel()
	directory, _ := releaseWithApps(t, everyApp())
	handler := serveFrom(t, directory)
	listed := coretest.Decode[ProgramList](t, get(t, handler, hubHost, "/programs").Body.Bytes())
	if len(listed.Apps) != len(everyApp()) || listed.BuiltAt != builtAt || len(listed.Items) != len(everyProgram()) {
		t.Fatalf("listed %+v", listed)
	}
	for _, app := range listed.Apps {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, httpx.BasePath+"/programs/"+app.Name, nil)
		request.Host = hubHost
		request.Header.Set("Range", "bytes=10-")
		request.Header.Set("If-Range", `"`+app.SHA256+`"`)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		coretest.WantStatus(t, response.Code, http.StatusPartialContent)
		if !bytes.Equal(response.Body.Bytes(), contentOf(app.Name)[10:]) {
			t.Errorf("%s goes on with another content", app.Name)
		}
		if isAndroid := response.Header().Get("Content-Type") == androidType; isAndroid != (app.OS == release.Android) {
			t.Errorf("%s has the headers %v", app.Name, response.Header())
		}
	}
}

func TestAReleaseWithoutAppsNamesNone(t *testing.T) {
	t.Parallel()
	handler := serveFrom(t, releaseOf(t, everyProgram()))
	if body := get(t, handler, hubHost, "/programs").Body.String(); strings.Contains(body, `"apps"`) {
		t.Fatalf("answers %s", body)
	}
	response := get(t, handler, hubHost, "/desktop-updates/darwin/arm64/app")
	coretest.WantStatus(t, response.Code, http.StatusNoContent)
	if response.Body.Len() != 0 {
		t.Fatalf("answers %s", response.Body)
	}
}

func TestADesktopAppGetsTheAnswerThatItsUpdaterReads(t *testing.T) {
	t.Parallel()
	directory, _ := releaseWithApps(t, everyApp())
	handler := serveFrom(t, directory)
	response := get(t, handler, hubHost, "/desktop-updates/darwin/arm64/app")
	coretest.WantStatus(t, response.Code, http.StatusOK)
	want := `{"version":"1.357.960","url":"http://hub.example.ts.net:7420/api/v1/programs/tsynapse-darwin-arm64.app.tar.gz","signature":"c2lnbmVk","pub_date":"2025-12-24T00:00:00Z","notes":"1.2.3"}`
	if got := strings.TrimSpace(response.Body.String()); got != want {
		t.Fatalf("answers %s, want %s", got, want)
	}
	for path, status := range map[string]int{
		"/desktop-updates/darwin/amd64/app":      http.StatusNoContent,
		"/desktop-updates/linux/amd64/appimage":  http.StatusNoContent,
		"/desktop-updates/linux/amd64/deb":       http.StatusOK,
		"/desktop-updates/android/arm64/apk":     http.StatusUnprocessableEntity,
		"/desktop-updates/windows/amd64/unknown": http.StatusUnprocessableEntity,
	} {
		if got := get(t, handler, hubHost, path).Code; got != status {
			t.Errorf("%s answers %d, want %d", path, got, status)
		}
	}
}

func TestAnAppThatIsNotInTheSignatureIsRefused(t *testing.T) {
	t.Parallel()
	_, described := releaseWithApps(t, everyApp())
	if err := described.validate(); err != nil || described.builtAt != builtAt {
		t.Fatalf("validate() = %v, built at %d", err, described.builtAt)
	}
	for name, change := range map[string]func(*manifest){
		"no apps":             func(m *manifest) { m.Apps = nil },
		"fewer apps":          func(m *manifest) { m.Apps = m.Apps[1:] },
		"another certificate": func(m *manifest) { m.Apps = everyApp(); m.Apps[0].Certificate = strings.Repeat("d", 64) },
		"a name like a program": func(m *manifest) {
			m.Apps = append([]ReleasedApp{}, m.Apps...)
			m.Apps[0].Name = "tsyn-linux-amd64"
		},
	} {
		changed := described
		change(&changed)
		if err := changed.validate(); err == nil {
			t.Errorf("%s is valid", name)
		}
	}
}
