package release

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func program(system, arch, minimum, suffix string) Program {
	return Program{
		Name: "tsyn-" + system + "-" + arch + suffix, OS: system, Arch: arch, MinimumSystem: minimum,
		SizeBytes: 1, SHA256: strings.Repeat("a", 64),
	}
}

func everything() Release {
	return Release{Version: "2026-12-24-0123456789ab", BuiltAt: 1_766_534_400, Programs: []Program{
		program("linux", "amd64", "", ""),
		program("linux", "arm64", "", ""),
		program("darwin", "amd64", "13.0", ""),
		program("darwin", "arm64", "13.0", ""),
		program("darwin", "amd64", "12.0", "-macos12"),
		program("darwin", "arm64", "12.0", "-macos12"),
		program("windows", "amd64", "", ".exe"),
		program("windows", "arm64", "", ".exe"),
	}}
}

func sign(t *testing.T, key ed25519.PrivateKey, statement string) Signed {
	t.Helper()
	return Signed{Statement: statement, Signature: base64.StdEncoding.EncodeToString(ed25519.Sign(key, []byte(purpose+statement)))}
}

func written(t *testing.T, described Release) string {
	t.Helper()
	content, err := json.Marshal(described)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestEveryComputerGetsItsProgram(t *testing.T) {
	t.Parallel()
	for name, test := range map[string]struct {
		system  System
		want    string
		refusal string
	}{
		"Monterey on Intel":         {System{"darwin", "amd64", 12}, "tsyn-darwin-amd64-macos12", ""},
		"Monterey on Apple silicon": {System{"darwin", "arm64", 12}, "tsyn-darwin-arm64-macos12", ""},
		"Ventura on Intel":          {System{"darwin", "amd64", 13}, "tsyn-darwin-amd64", ""},
		"a newer macOS":             {System{"darwin", "arm64", 26}, "tsyn-darwin-arm64", ""},
		"Linux on Intel":            {System{"linux", "amd64", 0}, "tsyn-linux-amd64", ""},
		"Linux on Arm":              {System{"linux", "arm64", 0}, "tsyn-linux-arm64", ""},
		"Windows on Intel":          {System{"windows", "amd64", 0}, "tsyn-windows-amd64.exe", ""},
		"Windows on Arm":            {System{"windows", "arm64", 0}, "tsyn-windows-arm64.exe", ""},
		"a Mac that is too old":     {System{"darwin", "amd64", 11}, "", "needs macOS 12 or newer, this computer has macOS 11"},
		"another processor":         {System{"linux", "riscv64", 0}, "", "no tsyn for linux on riscv64"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			chosen, err := everything().ProgramFor(test.system)
			if chosen.Name != test.want || (err == nil) != (test.refusal == "") {
				t.Fatalf("chose %q, %v, want %q", chosen.Name, err, test.want)
			}
			if err != nil && !strings.Contains(err.Error(), test.refusal) {
				t.Fatalf("ProgramFor() = %v, want %q", err, test.refusal)
			}
		})
	}
}

func TestThisComputerKnowsItself(t *testing.T) {
	t.Parallel()
	here, err := ThisSystem()
	if err != nil || here.OS != runtime.GOOS || (here.MacOS >= 12) != (runtime.GOOS == "darwin") {
		t.Fatalf("ThisSystem() = %+v, %v", here, err)
	}
	if _, err := everything().ProgramFor(here); err != nil {
		t.Fatal(err)
	}
}

func TestOnlyTheKnownKeyOpensARelease(t *testing.T) {
	t.Parallel()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	_, stranger, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	key, err := ReadKey(base64.StdEncoding.EncodeToString(public))
	if err != nil {
		t.Fatal(err)
	}
	statement := written(t, everything())
	good := sign(t, private, statement)
	opened, err := good.Open(key)
	if err != nil || opened.Version != everything().Version || len(opened.Programs) != len(everything().Programs) {
		t.Fatalf("Open() = %+v, %v", opened, err)
	}
	withoutPurpose := base64.StdEncoding.EncodeToString(ed25519.Sign(private, []byte(statement)))
	later := strings.Replace(statement, `"builtAt":1`, `"builtAt":2`, 1)
	for name, test := range map[string]struct {
		signed Signed
		want   error
	}{
		"nothing":                        {Signed{}, ErrUnsigned},
		"no signature":                   {Signed{Statement: statement}, ErrUnsigned},
		"another key":                    {sign(t, stranger, statement), ErrOtherKey},
		"a time that was changed":        {Signed{Statement: later, Signature: good.Signature}, ErrOtherKey},
		"a signature for something else": {Signed{Statement: statement, Signature: withoutPurpose}, ErrOtherKey},
		"no base64":                      {Signed{Statement: statement, Signature: "%"}, ErrOtherKey},
	} {
		if _, err := test.signed.Open(key); !errors.Is(err, test.want) {
			t.Errorf("%s: Open() = %v, want %v", name, err, test.want)
		}
	}
}

func TestASignedReleaseIsStillChecked(t *testing.T) {
	t.Parallel()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, change := range map[string]func(*Release){
		"a path as a name":  func(r *Release) { r.Programs[0].Name = "tsyn-../../x" },
		"a short checksum":  func(r *Release) { r.Programs[0].SHA256 = "abc" },
		"an empty program":  func(r *Release) { r.Programs[0].SizeBytes = 0 },
		"no time":           func(r *Release) { r.BuiltAt = 0 },
		"a strange version": func(r *Release) { r.Version = "../x" },
	} {
		described := everything()
		change(&described)
		if _, err := sign(t, private, written(t, described)).Open(public); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if _, err := sign(t, private, "{").Open(public); err == nil {
		t.Error("a broken text was accepted")
	}
	for _, text := range []string{"", "%", base64.StdEncoding.EncodeToString([]byte("short"))} {
		if _, err := ReadKey(text); err == nil {
			t.Errorf("ReadKey(%q) was accepted", text)
		}
	}
}

func apps() []App {
	checksum := strings.Repeat("a", 64)
	return []App{
		{Name: "tsynapse-android-arm64.apk", OS: Android, Arch: "arm64", Bundle: "apk", VersionCode: 1, Certificate: checksum, SizeBytes: 1, SHA256: checksum},
		{Name: "tsynapse-darwin-arm64.app.tar.gz", OS: "darwin", Arch: "arm64", Bundle: "app", Version: "1.2.3", MinimumSystem: "12.0", Signature: "c2lnbmVk", SizeBytes: 1, SHA256: checksum},
	}
}

func TestTheAppsBelongToTheSignedRelease(t *testing.T) {
	t.Parallel()
	public, private, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	described := everything()
	if strings.Contains(written(t, described), "apps") {
		t.Fatal("a release without apps names them")
	}
	described.Apps = apps()
	opened, err := sign(t, private, written(t, described)).Open(public)
	if err != nil || !slices.Equal(opened.Apps, described.Apps) || len(opened.Programs) != len(described.Programs) {
		t.Fatalf("Open() = %+v, %v", opened, err)
	}
	for name, change := range map[string]func([]App){
		"a program as an app":              func(apps []App) { apps[0].Name = "tsyn-android-arm64" },
		"a folder in the name":             func(apps []App) { apps[0].Name = "tsynapse-../a.apk" },
		"another kind of package":          func(apps []App) { apps[0].Bundle = "deb" },
		"another system":                   func(apps []App) { apps[0].OS = "ios" },
		"an Android app without a number":  func(apps []App) { apps[0].VersionCode = 0 },
		"an Android app without its maker": func(apps []App) { apps[0].Certificate = "" },
		"a desktop app without its maker":  func(apps []App) { apps[1].Signature = "" },
		"a signature that is none":         func(apps []App) { apps[1].Signature = "%" },
		"a version that is none":           func(apps []App) { apps[1].Version = "2026-12-24" },
		"no size":                          func(apps []App) { apps[1].SizeBytes = 0 },
		"no checksum":                      func(apps []App) { apps[1].SHA256 = "" },
	} {
		described.Apps = apps()
		change(described.Apps)
		if _, err := sign(t, private, written(t, described)).Open(public); err == nil {
			t.Errorf("%s is valid", name)
		}
	}
}
