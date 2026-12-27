package send

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func fill(t *testing.T, paths ...string) string {
	t.Helper()
	folder := filepath.Join(t.TempDir(), "Trip")
	for _, path := range paths {
		place := filepath.Join(folder, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(place), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(place, []byte(path), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func packOne(t *testing.T, common Parcel, paths ...string) Bundle {
	t.Helper()
	bundles, err := Pack(paths, common)
	if err != nil {
		t.Fatal(err)
	}
	if len(bundles) != 1 || !bundles[0].IsGroup() {
		t.Fatalf("%q make %+v", paths, bundles)
	}
	return bundles[0]
}

func TestAFolderGoesTogether(t *testing.T) {
	t.Parallel()
	folder := fill(t, "map.txt", "day 1/a.txt", "day 1/late/b.txt", "day 1/.DS_Store")
	bundle := packOne(t, Parcel{Keep: time.Hour}, folder)
	var places []string
	for _, parcel := range bundle.Parcels {
		member := parcel.membership()
		if member.Name != "Trip" || member.Count != 3 || member.Key != bundle.Parcels[0].Group.Key || parcel.Keep != time.Hour {
			t.Errorf("%s is sent as %+v", parcel.Path, member)
		}
		places = append(places, member.Folder+"|"+filepath.Base(parcel.Path))
	}
	if want := []string{"day 1|a.txt", "day 1/late|b.txt", "|map.txt"}; !slices.Equal(places, want) {
		t.Fatalf("the files are %q, want %q", places, want)
	}

	if again := packOne(t, Parcel{Keep: time.Hour}, folder); again.Parcels[0].Group.Key != bundle.Parcels[0].Group.Key {
		t.Error("the same command makes another group")
	}
	for name, other := range map[string]Parcel{"another time": {}, "another device": {Keep: time.Hour, Recipient: Recipient{ID: "n1"}}, "once more": {Keep: time.Hour, Again: true}} {
		if packOne(t, other, folder).Parcels[0].Group.Key == bundle.Parcels[0].Group.Key {
			t.Errorf("%s makes the same group", name)
		}
	}
	if err := os.WriteFile(filepath.Join(folder, "map.txt"), []byte("changed since"), 0o600); err != nil {
		t.Fatal(err)
	}
	if packOne(t, Parcel{Keep: time.Hour}, folder).Parcels[0].Group.Key == bundle.Parcels[0].Group.Key {
		t.Error("a changed folder makes the same group")
	}
}

func TestALinkToAFolderIsFollowedAndLinksInItAreCounted(t *testing.T) {
	t.Parallel()
	folder := fill(t, "map.txt", "day 1/a.txt")
	link := filepath.Join(t.TempDir(), "Latest")
	for name, target := range map[string]string{link: folder, filepath.Join(folder, "day 1", "again"): "a.txt", filepath.Join(folder, "up"): ".."} {
		if err := os.Symlink(target, name); err != nil {
			t.Skip("this computer makes no links", err)
		}
	}
	bundle := packOne(t, Parcel{}, link)
	if bundle.Name != "Latest" || len(bundle.Parcels) != 2 || bundle.LeftOut != 2 {
		t.Fatalf("the link makes %+v", bundle)
	}
	if _, err := newSender(t, newStorage(t)).SendBundle(t.Context(), bundle, func(int) {}); err != nil {
		t.Fatal(err)
	}
}

func TestMoreThanThreeFilesGoTogether(t *testing.T) {
	t.Parallel()
	folder := fill(t, "a", "b", "c", "d")
	paths := []string{}
	for _, name := range []string{"a", "b", "c", "d"} {
		paths = append(paths, filepath.Join(folder, name))
	}
	if bundle := packOne(t, Parcel{}, paths...); bundle.Name != "a and 3 more" || len(bundle.Parcels) != 4 {
		t.Fatalf("four files make %+v", bundle)
	}
	three, err := Pack(paths[:3], Parcel{})
	if err != nil || len(three) != 3 || three[0].IsGroup() || three[2].Name != "c" {
		t.Fatalf("three files make %+v, %v", three, err)
	}
	mixed, err := Pack([]string{paths[0], folder, "-"}, Parcel{})
	if err != nil || len(mixed) != 3 || !mixed[0].IsGroup() || mixed[1].IsGroup() || mixed[2].Name != "-" {
		t.Fatalf("a folder and files make %+v, %v", mixed, err)
	}
}

func TestAFolderThatCannotGoTogether(t *testing.T) {
	t.Parallel()
	paths := make([]string, mostInGroup+1)
	for index := range paths {
		paths[index] = fmt.Sprint(index)
	}
	for folder, reason := range map[string]string{
		fill(t, paths...):    "Pack it into one file first",
		fill(t, ".DS_Store"): "there is no file in",
	} {
		if _, err := Pack([]string{folder}, Parcel{}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("error = %v, want %q", err, reason)
		}
	}
}

func TestAGroupReachesTheHub(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	bundle := packOne(t, Parcel{}, fill(t, "day 1/a.txt"))
	if way, err := newSender(t, hub).Send(t.Context(), bundle.Parcels[0]); err != nil || way != Through {
		t.Fatalf("Send() = %s, %v", way, err)
	}
	group, _ := hub.only().about["group"].(map[string]any)
	if group["key"] != bundle.Parcels[0].Group.Key || group["name"] != "Trip" || group["count"] != 1.0 || group["folder"] != "day 1" {
		t.Fatalf("the hub is told %+v", group)
	}
}

func TestAnOlderHubGetsSingleFiles(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	hub.knowsNoGroups = true
	parcel := packOne(t, Parcel{}, fill(t, "day 1/a.txt")).Parcels[0]
	if way, err := newSender(t, hub).Send(t.Context(), parcel); err != nil || way != Through {
		t.Fatalf("Send() = %s, %v", way, err)
	}
	if _, isTold := hub.only().about["group"]; isTold {
		t.Fatalf("the hub is told %+v", hub.only().about)
	}
}

func TestADeletedGroupSaysHowToSendItAgain(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	hub.refuse["POST /api/v1/uploads"] = http.StatusGone
	parcel := packOne(t, Parcel{}, fill(t, "a.txt")).Parcels[0]
	if _, err := newSender(t, hub).Send(t.Context(), parcel); err == nil || !strings.Contains(err.Error(), "--again") {
		t.Fatalf("error = %v", err)
	}
}
