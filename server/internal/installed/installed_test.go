package installed

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), Mode); err != nil {
		t.Fatal(err)
	}
}

func contents(t *testing.T, folder string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(folder)
	if err != nil {
		t.Fatal(err)
	}
	found := map[string]string{}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(folder, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		found[strings.TrimSuffix(entry.Name(), windowsEnd)] = string(content)
	}
	return found
}

func onEverySystem(t *testing.T, try func(t *testing.T, place Place)) {
	t.Helper()
	for _, system := range []string{"darwin", "linux", "windows"} {
		t.Run(system, func(t *testing.T) {
			t.Parallel()
			try(t, At(t.TempDir(), system))
		})
	}
}

func TestANodeOnTrialNamesThePlaceThatItGets(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		elsewhere := filepath.Join(place.Folder(), "elsewhere", "tsyn")
		for program, want := range map[string]string{
			place.Next():    place.Program(),
			place.Program(): place.Program(),
			elsewhere:       elsewhere,
		} {
			if got := place.afterSwap(program); got != want {
				t.Errorf("%s is named %s, want %s", program, got, want)
			}
		}
	})
}

func TestTheNextProgramTakesThePlaceAndTheOldOneStays(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		write(t, place.Program(), "one")
		for _, next := range []string{"two", "three"} {
			write(t, place.Next(), next)
			if err := place.Swap(); err != nil {
				t.Fatal(err)
			}
		}
		found := contents(t, place.Folder())
		if len(found) != 2 || found["tsyn"] != "three" || found["tsyn.previous"] != "two" {
			t.Fatalf("found %q", found)
		}
	})
}

func TestTheProgramBeforeComesBackAndCanGoAgain(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		write(t, place.Program(), "two")
		write(t, place.Previous(), "one")
		for _, want := range []string{"one", "two", "one"} {
			other := contents(t, place.Folder())["tsyn"]
			if err := place.BringBack(); err != nil {
				t.Fatal(err)
			}
			if found := contents(t, place.Folder()); found["tsyn.next"] != want || found["tsyn.previous"] != want || found["tsyn"] != other {
				t.Fatalf("found %q before %s took its place", found, want)
			}
			if err := place.Swap(); err != nil {
				t.Fatal(err)
			}
			if found := contents(t, place.Folder()); len(found) != 2 || found["tsyn"] != want || found["tsyn.previous"] != other {
				t.Fatalf("found %q", found)
			}
		}
	})
}

func TestASwapThatFailsLeavesTheProgram(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		write(t, place.Program(), "one")
		write(t, place.Previous(), "zero")
		if err := place.Swap(); err == nil {
			t.Fatal("nothing took the place of the program")
		}
		if found := contents(t, place.Folder()); len(found) != 2 || found["tsyn"] != "one" || found["tsyn.previous"] != "zero" {
			t.Fatalf("found %q", found)
		}
	})
}

func TestAProgramIsPutInPlace(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		from := filepath.Join(t.TempDir(), "downloaded")
		for _, content := range []string{"one", "two"} {
			write(t, from, content)
			if err := place.Put(from); err != nil {
				t.Fatal(err)
			}
			if found := contents(t, place.Folder()); found["tsyn"] != content {
				t.Fatalf("found %q", found)
			}
		}
		if err := place.Put(filepath.Join(place.Folder(), "missing")); err == nil {
			t.Fatal("a missing program was put in place")
		}
		if found := contents(t, place.Folder()); found["tsyn"] != "two" {
			t.Fatalf("found %q", found)
		}
		if replaced := len(place.Replaced()); (replaced > 0) != place.isWindows {
			t.Fatalf("%d replaced programs are left", replaced)
		}
	})
}

func TestEveryFileOfAnUpdateIsKnown(t *testing.T) {
	t.Parallel()
	onEverySystem(t, func(t *testing.T, place Place) {
		files := []string{place.Next(), place.Previous(), place.Unfinished(), place.Part("0123"), place.Program() + awayMark + "1", place.Previous() + awayMark + "2"}
		for _, path := range files {
			write(t, path, "left")
		}
		leftovers := place.Leftovers()
		slices.Sort(files)
		slices.Sort(leftovers)
		if !slices.Equal(files, leftovers) {
			t.Fatalf("leftovers = %q, want %q", leftovers, files)
		}
	})
}

func TestTheChecksumOfAFile(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "file")
	write(t, path, "abc")
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if sum, err := Checksum(path); err != nil || sum != want {
		t.Fatalf("Checksum() = %q, %v", sum, err)
	}
	if _, err := Checksum(path + "-missing"); !os.IsNotExist(err) {
		t.Fatalf("Checksum() of nothing = %v", err)
	}
}
