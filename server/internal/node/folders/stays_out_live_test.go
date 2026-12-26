//go:build unix

package folders

import (
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"testing"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

func TestLiveWhatStaysOutNeitherLeavesNorArrives(t *testing.T) {
	newest := os.Getenv(liveProgram)
	if newest == "" {
		t.Skip("set " + liveProgram + " to the path of Syncthing")
	}
	p := pair{t, newRealBench(t, newest, false), newRealBench(t, newest, false)}
	const inside = "Synced/Personal/"
	secrets := []string{".ssh/id", "deep/.Config/settings", "deep/profile/key4.db", "deep/profile/Login Data", "deep/Profile 2/Cookies", "deep/one/two/.config/three", "deep/.docker/config.json"}
	ordinary := []string{"letter.txt", ".gitignore", "deep/.editorconfig", "deep/bin/note.txt", "deep/PowerShell/note.txt", "deep/.docker/Dockerfile", "deep/Cookies/recipe.txt"}
	for _, name := range append(secrets, ordinary...) {
		p.one.write(inside+name, "from the owner")
	}
	p.one.write(inside+".stignore", "!.config\n#include more.txt\n*.tmp\n")
	p.one.write(inside+"more.txt", "nothing\n")
	folder := p.one.folder("Personal")
	folder.MayHoldFiles = true
	reports := func(b *bench) nodelink.FoldersReport { report, _ := b.keeper.reported(); return report }
	for _, b := range []*bench{p.one, p.two} {
		b.want(folder)
		p.until("an engine runs", func() bool { return b.keeper.shown() != nil })
	}
	meet := func(b, other *bench) {
		wanted := folder
		wanted.Peers = []nodelink.FolderPeer{{Name: "other", EngineID: reports(other).EngineID, Address: "127.0.0.1:" + port(reports(other))}}
		b.want(wanted)
	}
	meet(p.one, p.two)
	meet(p.two, p.one)
	isInSync := func() bool {
		one, two := p.states()
		return len(one.Peers) == 1 && len(two.Peers) == 1 && one.Peers[0].IsLinked && hasAll(one, two) && hasAll(two, one)
	}
	p.until("in sync", func() bool { return isInSync() && p.two.has(inside+"letter.txt") })
	for _, name := range ordinary {
		if !p.two.has(inside + name) {
			t.Errorf("%s did not arrive", name)
		}
	}
	for _, name := range secrets {
		if p.two.has(inside + name) {
			t.Errorf("%s left its computer", name)
		}
	}

	planted := []string{"bin/tool", "PowerShell/profile.ps1", "windowspowershell/profile.ps1", ".ssh/authorized_keys", ".STIGNORE", "deep/.mozilla/user.js"}
	if err := os.WriteFile(filepath.Join(p.two.home, inside, ".stignore"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range planted {
		p.two.write(inside+name, "planted")
	}
	if err := os.WriteFile(filepath.Join(p.two.home, inside, "more.txt"), []byte("!bin\n!.ssh\n!PowerShell\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	scan := func(b *bench) {
		if err := b.keeper.shown().client.call(t.Context(), http.MethodPost, "db/scan", nil, nil); err != nil {
			t.Fatal(err)
		}
	}
	scan(p.two)
	for _, name := range planted {
		p.until("the owner was offered "+name, func() bool {
			place := "db/file?" + url.Values{"folder": {folder.ID}, "file": {name}}.Encode()
			return p.one.keeper.shown().client.call(t.Context(), http.MethodGet, place, nil, nil) == nil
		})
	}
	p.until("the included file arrived", func() bool {
		content, _ := os.ReadFile(filepath.Join(p.one.home, inside, "more.txt"))
		return string(content) == "!bin\n!.ssh\n!PowerShell\n"
	})
	scan(p.one)
	p.two.write(inside+"last.txt", "the last one")
	scan(p.two)
	p.until("in sync at the end", func() bool { return p.one.has(inside+"last.txt") && isInSync() })
	for _, name := range planted {
		if p.one.has(inside + name) {
			t.Errorf("%s arrived at the owner", name)
		}
	}

	if err := os.RemoveAll(filepath.Join(p.two.home, inside, "deep")); err != nil {
		t.Fatal(err)
	}
	scan(p.two)
	p.until("the reason is known", func() bool {
		one, _ := p.states()
		return one.Phase == nodelink.FolderRests && one.Leftovers == 1 && one.Failed == 1
	})
	for _, name := range secrets {
		if !p.one.has(inside + name) {
			t.Errorf("%s of the owner is gone", name)
		}
	}
	if err := os.RemoveAll(filepath.Join(p.one.home, inside, "deep")); err != nil {
		t.Fatal(err)
	}
	scan(p.one)
	p.until("in sync without the folder", isInSync)
}
