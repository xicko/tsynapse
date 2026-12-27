package send

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func link(t *testing.T, target, place string) {
	t.Helper()
	if err := os.Symlink(target, place); err != nil {
		t.Skip("this computer makes no links", err)
	}
}

func TestOnlyWhatLiesInTheFolderIsPacked(t *testing.T) {
	t.Parallel()
	folder := fill(t, "out/report.pdf", "out/day 1/a.txt")
	outside := write(t, someContent(30))
	link(t, outside, filepath.Join(folder, "stolen.pdf"))
	link(t, filepath.Dir(outside), filepath.Join(folder, "stolen"))
	link(t, "out/report.pdf", filepath.Join(folder, "latest.pdf"))
	link(t, folder, filepath.Join(filepath.Dir(folder), "other name"))
	for path, want := range map[string]struct {
		place string
		size  int64
		files int
	}{
		"out/report.pdf":                        {"out/report.pdf", 14, 1},
		filepath.Join(folder, "out/report.pdf"): {"out/report.pdf", 14, 1},
		"latest.pdf":                            {"out/report.pdf", 14, 1},
		"out":                                   {"out", 29, 2},
		".":                                     {"Trip", 29, 2},
		filepath.Join(folder, "..", "Trip/out/../."): {"Trip", 29, 2},
	} {
		packed, err := PackWithin(filepath.Join(filepath.Dir(folder), "other name"), path, Parcel{})
		if err != nil || packed.Place != want.place || packed.SizeBytes != want.size || len(packed.Bundle.Parcels) != want.files {
			t.Errorf("%s is packed as %+v, %v, want %+v", path, packed, err, want)
		}
	}
	for _, path := range []string{"stolen.pdf", "stolen", "stolen/report.pdf", outside, "..", "../..", "/", "none.pdf", "../none.pdf"} {
		if packed, err := PackWithin(folder, path, Parcel{}); !errors.Is(err, ErrOutside) {
			t.Errorf("%s is packed as %+v, %v", path, packed, err)
		}
	}
}

func TestOneFileIsPackedAndNothingElse(t *testing.T) {
	t.Parallel()
	folder := fill(t, "out/report.pdf")
	if err := os.Mkdir(filepath.Join(folder, "empty"), 0o700); err != nil {
		t.Fatal(err)
	}
	if packed, err := PackFileWithin(folder, "out/report.pdf"); err != nil || packed.SizeBytes != 14 {
		t.Errorf("the file is packed as %+v, %v", packed, err)
	}
	for path, want := range map[string]error{"out": ErrFolder, "empty": ErrFolder, ".": ErrFolder, "..": ErrOutside, "none.pdf": ErrOutside} {
		if packed, err := PackFileWithin(folder, path); !errors.Is(err, want) {
			t.Errorf("%s is packed as %+v, %v, want %v", path, packed, err, want)
		}
	}
}

func TestAFileThatBecomesALinkOutOfTheFolderIsNotSent(t *testing.T) {
	t.Parallel()
	folder := fill(t, "out/report.pdf")
	secret := write(t, []byte("out/report.pdf"))
	packed, err := PackWithin(folder, "out/report.pdf", Parcel{})
	if err != nil {
		t.Fatal(err)
	}
	before := packed.Bundle.Parcels[0].seen.written
	if err := errors.Join(os.Chtimes(secret, before, before), os.RemoveAll(filepath.Join(folder, "out"))); err != nil {
		t.Fatal(err)
	}
	link(t, filepath.Dir(secret), filepath.Join(folder, "out"))
	hub := newStorage(t)
	if way, err := newSender(t, hub).SendBundle(t.Context(), packed.Bundle, func(int) {}); err == nil || len(hub.uploads) != 0 {
		t.Fatalf("SendBundle() = %q, %v, and the hub has %d uploads", way, err, len(hub.uploads))
	}
}

func TestWhatChangedSinceItWasPackedIsNotSent(t *testing.T) {
	t.Parallel()
	folder := fill(t, "a.txt", "b.txt", "c.txt")
	packed, err := PackWithin(folder, ".", Parcel{})
	if err != nil {
		t.Fatal(err)
	}
	if err := errors.Join(
		os.WriteFile(filepath.Join(folder, "b.txt"), []byte("other"), 0o600),
		os.Chtimes(filepath.Join(folder, "b.txt"), time.Time{}, time.Now().Add(time.Hour)),
		os.WriteFile(filepath.Join(folder, "d.txt"), []byte("new"), 0o600),
	); err != nil {
		t.Fatal(err)
	}
	hub := newStorage(t)
	_, err = newSender(t, hub).SendBundle(t.Context(), packed.Bundle, func(int) {})
	if !errors.Is(err, ErrChanged) || !strings.HasPrefix(err.Error(), "1 of 3 files of Trip were not sent: ") {
		t.Fatalf("the change is told as %v", err)
	}
	var names []string
	for _, arrived := range hub.uploads {
		name, _ := arrived.about["name"].(string)
		names = append(names, name)
	}
	slices.Sort(names)
	if !slices.Equal(names, []string{"a.txt", "c.txt"}) {
		t.Fatalf("the hub has %q", names)
	}
}

func TestABundleFindsItsRecipientLater(t *testing.T) {
	t.Parallel()
	packed, err := PackWithin(fill(t, "a.txt", "b.txt"), ".", Parcel{})
	if err != nil {
		t.Fatal(err)
	}
	keys := map[string]bool{packed.Bundle.Parcels[0].Group.Key: true}
	for _, id := range []string{"n4", "n5", "n4"} {
		addressed := packed.Bundle.To(Recipient{ID: id})
		for _, parcel := range addressed.Parcels {
			if parcel.Recipient.ID != id || parcel.Group.Key != addressed.Parcels[0].Group.Key || parcel.Group.Count != 2 {
				t.Fatalf("for %s it is %+v", id, parcel)
			}
		}
		keys[addressed.Parcels[0].Group.Key] = true
	}
	if len(keys) != 3 || packed.Bundle.Parcels[0].Recipient.ID != "" {
		t.Fatalf("there are %d groups for two devices and none, and the bundle is now for %q", len(keys), packed.Bundle.Parcels[0].Recipient.ID)
	}
}

func TestABundleSaysWhichWayItWent(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	bundle := packOne(t, Parcel{}, fill(t, "a.txt", "b.txt"))
	begun := 0
	for _, want := range []Way{Through, Earlier} {
		if way, err := newSender(t, hub).SendBundle(t.Context(), bundle, func(int) { begun++ }); err != nil || way != want {
			t.Fatalf("SendBundle() = %q, %v, want %q", way, err, want)
		}
	}
	stopped, stop := context.WithCancel(t.Context())
	stop()
	if _, err := newSender(t, hub).SendBundle(stopped, bundle, func(int) { begun++ }); !errors.Is(err, context.Canceled) || begun != 5 {
		t.Fatalf("after a stop: %v, and %d files were begun", err, begun)
	}
}
