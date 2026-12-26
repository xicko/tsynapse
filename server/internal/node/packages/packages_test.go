package packages

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func write(t *testing.T, text string, path ...string) {
	t.Helper()
	whole := filepath.Join(path...)
	if err := os.MkdirAll(filepath.Dir(whole), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(whole, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
}

func receiptOf(requested bool, tap string) string {
	return fmt.Sprintf(`{"homebrew_version":"5.1.1","installed_as_dependency":%v,"installed_on_request":%v,"source":{"spec":"stable","tap":%q}}`, !requested, requested, tap)
}

func only(t *testing.T, sources ...source) nodelink.PackageList {
	t.Helper()
	collected := collect(t.Context(), sources)
	if len(collected.Lists) != 1 {
		t.Fatalf("%d lists were collected", len(collected.Lists))
	}
	return collected.Lists[0]
}

func shown(list nodelink.PackageList) string {
	var names []string
	for _, entry := range list.Packages {
		names = append(names, strings.Trim(string(entry.Kind)+" "+entry.Name+" "+entry.Number, " "))
	}
	return strings.Join(names, ", ")
}

func TestHomebrewIsReadFromItsReceipts(t *testing.T) {
	t.Parallel()
	first, second, missing := t.TempDir(), t.TempDir(), t.TempDir()
	write(t, "", first, "bin", "brew")
	write(t, receiptOf(true, "homebrew/core"), first, "Cellar", "git", "2.52.0", receiptName)
	write(t, receiptOf(false, "homebrew/core"), first, "Cellar", "pcre2", "10.47", receiptName)
	write(t, receiptOf(false, "acme/tools"), first, "Cellar", "plan", "1.0", receiptName)
	write(t, receiptOf(true, "acme/tools"), first, "Cellar", "plan", "1.1", receiptName)
	write(t, receiptOf(true, "ada:secret@git.example.com/x"), first, "Cellar", "hidden", "1", receiptName)
	write(t, "", first, "Cellar", "torn", "1", "bin", "torn")
	write(t, receiptOf(true, "homebrew/cask"), first, "Caskroom", "firefox", ".metadata", receiptName)
	write(t, receiptOf(false, "homebrew/cask"), first, "Caskroom", "came-along", ".metadata", receiptName)
	write(t, "", first, "Caskroom", "older", "1.0", "older.pkg")
	write(t, "", second, "bin", "brew")
	write(t, receiptOf(true, "homebrew/core"), second, "Cellar", "git", "2.50.0", receiptName)
	write(t, receiptOf(true, "homebrew/core"), second, "Cellar", "jq", "1.8", receiptName)

	list := only(t, homebrew([]string{first, second, missing}))
	if want := "cask firefox, cask older, formula acme/tools/plan, formula git, formula jq"; shown(list) != want || list.Problem != "" {
		t.Errorf("Homebrew is read as %s (%s)", shown(list), list.Problem)
	}
	write(t, "{", second, "Cellar", "jq", "1.8", receiptName)
	if list := only(t, homebrew([]string{first, second})); list.Problem != errReceipts.Error() || len(list.Packages) != 4 {
		t.Errorf("a broken receipt gives %s (%s)", shown(list), list.Problem)
	}
}

func TestAptLeavesOutWhatCameWithTheSystem(t *testing.T) {
	t.Parallel()
	var packed bytes.Buffer
	writer := gzip.NewWriter(&packed)
	if _, err := writer.Write([]byte("Package: ubuntu-desktop\nStatus: install ok installed\n\nPackage: nano\n")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	status := filepath.Join(t.TempDir(), "initial-status.gz")
	write(t, packed.String(), status)
	answers := map[string]string{
		"apt-mark":   "bash\ngh\nnano\nremoved\nubuntu-desktop\nlibgtk:i386\n",
		"dpkg-query": "installed\trequired\tbash\ninstalled\textra\tgh\ninstalled\toptional\tnano\nconfig-files\toptional\tremoved\ninstalled\toptional\tubuntu-desktop\ninstalled\toptional\tlibgtk\ninstalled\toptional\tcame-along\n",
	}
	ubuntu := debian{firstStatus: status, ask: func(_ context.Context, program string, _ ...string) (string, error) {
		return answers[program], nil
	}}
	if list := only(t, source{manager: nodelink.ManagerAPT, read: ubuntu.read}); shown(list) != "gh, libgtk" {
		t.Errorf("apt is read as %s", shown(list))
	}
}

func TestAComputerWithoutAPackageManagerHasNoList(t *testing.T) {
	t.Parallel()
	isMissing := func(context.Context, string, ...string) (string, error) {
		return "", fmt.Errorf("start it: %w", exec.ErrNotFound)
	}
	collected := collect(t.Context(), []source{
		homebrew([]string{t.TempDir()}),
		{manager: nodelink.ManagerAPT, read: debian{ask: isMissing}.read},
		appStore{folder: t.TempDir(), ask: isMissing}.source(),
		winget{ask: isMissing, program: func(context.Context) (string, error) { return "", exec.ErrNotFound }}.source(),
	})
	if collected.Lists == nil || len(collected.Lists) > 0 {
		t.Errorf("the lists are %+v", collected.Lists)
	}
}

const exportedByWinget = "\ufeff" + `{
  "$schema": "https://aka.ms/winget-packages.schema.2.0.json",
  "CreationDate": "2026-12-25T20:00:00.000-00:00",
  "Sources": [
    {"Packages": [{"PackageIdentifier": "Mozilla.Firefox"}, {"PackageIdentifier": "Git.Git", "Version": "2.52.0"}],
     "SourceDetails": {"Argument": "https://cdn.winget.microsoft.com/cache", "Identifier": "Microsoft.Winget.Source_8wekyb3d8bbwe", "Name": "winget", "Type": "Microsoft.PreIndexed.Package"}},
    {"Packages": [{"PackageIdentifier": "9NBLGGH4NNS1"}],
     "SourceDetails": {"Argument": "https://storeedgefd.dsx.mp.microsoft.com/v9.0", "Identifier": "StoreEdgeFD", "Name": "msstore", "Type": "Microsoft.Rest"}},
    {"Packages": [{"PackageIdentifier": "Acme.Secret"}],
     "SourceDetails": {"Argument": "https://ada:secret@packages.example.com/", "Identifier": "acme", "Name": "acme", "Type": "Microsoft.Rest"}}
  ],
  "WinGetVersion": "1.12.350"
}`

func TestWingetTellsNothingOfOtherRegistries(t *testing.T) {
	t.Parallel()
	refusesStore := false
	windows := winget{
		program: func(context.Context) (string, error) { return "winget", nil },
		ask: func(_ context.Context, _ string, arguments ...string) (string, error) {
			if slices.Contains(arguments, "--accept-source-agreements") {
				t.Error("nobody said yes to an agreement")
			}
			if refusesStore && !slices.Contains(arguments, communitySource) {
				return "", errors.New("exit status 0x8a150044")
			}
			return "", os.WriteFile(arguments[slices.Index(arguments, "--output")+1], []byte(exportedByWinget), 0o600)
		},
	}
	want := "Git.Git, Mozilla.Firefox, store 9NBLGGH4NNS1"
	if list := only(t, windows.source()); shown(list) != want || list.Problem != "" {
		t.Errorf("winget is read as %s (%s)", shown(list), list.Problem)
	}
	refusesStore = true
	if list := only(t, windows.source()); shown(list) != want || list.Problem != errWithoutMore.Error() {
		t.Errorf("winget without the store is read as %s (%s)", shown(list), list.Problem)
	}
}

func TestAnAppOfTheStoreHasItsNumber(t *testing.T) {
	t.Parallel()
	folder := t.TempDir()
	write(t, "", folder, "Plan & Draw.app", "Contents", "_MASReceipt", "receipt")
	write(t, "", folder, "Unknown.app", "Contents", "_MASReceipt", "receipt")
	write(t, "", folder, "By hand.app", "Contents", "Info.plist")
	mac := appStore{folder: folder, ask: func(_ context.Context, _ string, arguments ...string) (string, error) {
		if strings.HasSuffix(arguments[len(arguments)-1], "Unknown.app") {
			return "(null)", nil
		}
		return "497799835", nil
	}}
	if list := only(t, mac.source()); shown(list) != "Plan & Draw 497799835, Unknown" {
		t.Errorf("the App Store is read as %s", shown(list))
	}
}

func TestOtherAppsAreThoseThatNoManagerBrought(t *testing.T) {
	t.Parallel()
	folder, brew := t.TempDir(), t.TempDir()
	for _, path := range []string{"Sketches.app", "Browser.app", "Meet.app", "Renamed.app", "Safari.app", ".Helper.app", "Suite 3/Paint.app", "Suite 3/deeper/Tool.app"} {
		write(t, "", folder, path, "Contents", "Info.plist")
	}
	write(t, "", folder, "Suite 3", "Bought.app", "Contents", "_MASReceipt", "receipt")
	write(t, `{"uninstall_artifacts":[{"app":["Browser.app"]},{"zap":[{"trash":"~/Library/Browser"}]}]}`, brew, "Caskroom", "browser", ".metadata", receiptName)
	write(t, `{"uninstall_artifacts":[{"uninstall":[{"delete":["/Applications/Meet.app"]}]},{"app":["Old.app",{"target":"Renamed.app"}]}]}`, brew, "Caskroom", "meet", ".metadata", receiptName)
	mac := otherApps{folder: folder, homebrew: []string{brew, t.TempDir()}}
	if list := only(t, mac.source()); shown(list) != "Paint, Sketches" || list.Problem != "" {
		t.Errorf("the other apps are %s (%s)", shown(list), list.Problem)
	}
	bought := appStore{folder: folder, ask: func(context.Context, string, ...string) (string, error) { return "12", nil }}
	if list := only(t, bought.source()); shown(list) != "Bought 12" {
		t.Errorf("the App Store is read as %s", shown(list))
	}
	write(t, "{", brew, "Caskroom", "browser", ".metadata", receiptName)
	if list := only(t, mac.source()); shown(list) != "Browser, Paint, Sketches" || list.Problem != errUnreadCasks.Error() {
		t.Errorf("with a broken receipt the other apps are %s (%s)", shown(list), list.Problem)
	}
}

func TestAListThatIsTooLongIsCut(t *testing.T) {
	t.Parallel()
	list := only(t, source{manager: nodelink.ManagerAPT, read: func(context.Context) ([]nodelink.Package, error) {
		var many []nodelink.Package
		for number := range nodelink.MostPackages + 5 {
			many = append(many, nodelink.Package{Name: fmt.Sprintf("tool-%d", number)})
		}
		return many, nil
	}})
	if len(list.Packages) != nodelink.MostPackages || list.Problem == "" {
		t.Errorf("%d programs are told (%s)", len(list.Packages), list.Problem)
	}
}
