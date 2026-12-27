package backup

import (
	"bytes"
	"context"
	"errors"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/iotest"
	"time"

	"github.com/xicko/tsynapse/server/internal/until"
)

const (
	victimSource = "TSYN_TEST_VICTIM_SOURCE"
)

var errCut = errors.New("the connection broke")

type vaultSource struct {
	vault  *Vault
	cutAt  map[string]int64
	slow   bool
	served map[string]int64
}

func (s *vaultSource) Backup(_ context.Context, name string, offset int64) (io.ReadCloser, int64, error) {
	file, err := s.vault.Open(name)
	return s.rest(name, file, err, offset)
}

func (s *vaultSource) Content(_ context.Context, checksum string, offset int64) (io.ReadCloser, int64, error) {
	file, err := s.vault.OpenContent(checksum)
	return s.rest(checksum, file, err, offset)
}

func (s *vaultSource) rest(name string, file *os.File, err error, offset int64) (io.ReadCloser, int64, error) {
	if errors.Is(err, ErrUnknown) {
		return nil, 0, ErrGone
	}
	if err != nil {
		return nil, 0, err
	}
	information, err := file.Stat()
	if err != nil {
		return nil, 0, err
	}
	length := information.Size() - offset
	var content io.Reader = io.NewSectionReader(file, offset, length)
	if cut, isCut := s.cutAt[name]; isCut {
		delete(s.cutAt, name)
		content = io.MultiReader(io.LimitReader(content, cut), iotest.ErrReader(errCut))
	}
	if s.slow {
		content = slowReader{content}
	}
	if s.served == nil {
		s.served = map[string]int64{}
	}
	s.served[name] += length
	return struct {
		io.Reader
		io.Closer
	}{content, file}, length, nil
}

type slowReader struct{ io.Reader }

func (r slowReader) Read(target []byte) (int, error) {
	<-time.After(time.Millisecond)
	return r.Reader.Read(target[:min(len(target), 8<<10)])
}

func copyOf(t *testing.T, copies *Vault, source Source, wanted Kept) error {
	t.Helper()
	return copies.Copy(t.Context(), source, wanted, wanted.CreatedAt)
}

func TestACopyElsewhereBringsBackEverythingOnANewServer(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addNote(t, "a note")
	photo, twin := place.addFile(t, "a photo"), place.addFile(t, "a photo")
	video := place.addFile(t, strings.Repeat("a video", 100_000))
	first := place.keep(t, night(0), "")
	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	source := &vaultSource{vault: place.vault}
	if err := copyOf(t, copies, source, first.Kept); err != nil {
		t.Fatal(err)
	}
	late := place.addFile(t, "made later")
	place.addNote(t, "a second note")
	second := place.keep(t, night(1), "")
	source.served = nil
	if err := copyOf(t, copies, source, second.Kept); err != nil {
		t.Fatal(err)
	}
	if want := []string{digestOf([]byte("made later")), second.Name}; !slices.Equal(slices.Sorted(maps.Keys(source.served)), want) {
		t.Fatalf("the second copy fetched %v", source.served)
	}
	if isWhole, err := copies.IsWhole(second.Name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
	before := place.hubPlace.contents(t)

	var exported bytes.Buffer
	summary, err := copies.Export(t.Context(), second.Name, &exported, false)
	if err != nil || summary.Files != 4 {
		t.Fatalf("Export() = %+v, %v", summary, err)
	}
	server := keptPlace{hubPlace: newEmptyPlace(t)}
	restored, err := Restore(t.Context(), server.Place, &exported, Options{})
	if err != nil || restored.Files != 4 {
		t.Fatalf("Restore() = %+v, %v", restored, err)
	}
	wantSame(t, server.hubPlace.contents(t), before)
	for id, want := range map[string]string{
		server.content(t, photo): "a photo", server.content(t, twin): "a photo",
		server.content(t, video): strings.Repeat("a video", 100_000), server.content(t, late): "made later",
	} {
		if id != want {
			t.Errorf("a file is %.20q, want %.20q", id, want)
		}
	}
}

func TestACopyGoesOnWhereItStopped(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	content := strings.Repeat("a long video", 50_000)
	place.addFile(t, content)
	saved := place.keep(t, savedAt, "")
	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	checksum := digestOf([]byte(content))
	source := &vaultSource{vault: place.vault, cutAt: map[string]int64{saved.Name: 1000, checksum: 400_000}}
	for range 2 {
		if err := copyOf(t, copies, source, saved.Kept); !errors.Is(err, errCut) {
			t.Fatalf("Copy() = %v", err)
		}
		if kept, err := copies.List(savedAt); err != nil || len(kept) != 0 {
			t.Fatalf("an unfinished copy counts: %v, %v", kept, err)
		}
	}
	source.served = nil
	if err := copyOf(t, copies, source, saved.Kept); err != nil {
		t.Fatal(err)
	}
	if want := int64(len(content) - 400_000); source.served[checksum] != want || source.served[saved.Name] != 0 {
		t.Fatalf("fetched %v again, want only the last %d bytes", source.served, want)
	}
	if isWhole, err := copies.IsWhole(saved.Name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
}

func TestADamagedFileOfTheHubIsNamedAndNotCopied(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addFile(t, "a photo")
	place.addFile(t, "a letter")
	saved := place.keep(t, savedAt, "")
	photo, letter := digestOf([]byte("a photo")), digestOf([]byte("a letter"))
	place.damage(t, contentName(photo))
	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	source := &vaultSource{vault: place.vault}
	var unusable *UnusableError
	if err := copyOf(t, copies, source, saved.Kept); !errors.As(err, &unusable) || !slices.Equal(unusable.Checksums, []string{photo}) {
		t.Fatalf("Copy() = %v", err)
	}
	if damaged, err := place.vault.ExamineContents(t.Context(), always); err != nil || len(damaged) != 1 {
		t.Fatalf("the hub finds %q, %v", damaged, err)
	}
	source.served = nil
	if err := copyOf(t, copies, source, saved.Kept); !errors.As(err, &unusable) {
		t.Fatalf("Copy() = %v", err)
	}
	if source.served[letter] != 0 {
		t.Fatalf("fetched %v again", source.served)
	}
}

func TestACopyThatWasDamagedLaterIsFetchedAgain(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	place.addFile(t, "a photo")
	saved := place.keep(t, savedAt, "")
	copies := openVault(t, filepath.Join(t.TempDir(), "copies"))
	source := &vaultSource{vault: place.vault}
	if err := copyOf(t, copies, source, saved.Kept); err != nil {
		t.Fatal(err)
	}
	checksum := digestOf([]byte("a photo"))
	if err := copies.folder.WriteFile(contentName(checksum), []byte("a photu"), entryMode); err != nil {
		t.Fatal(err)
	}
	if damaged, err := copies.ExamineContents(t.Context(), always); err != nil || len(damaged) != 1 {
		t.Fatalf("found %q, %v", damaged, err)
	}
	if isWhole, err := copies.IsWhole(saved.Name); isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
	if _, err := copies.Export(t.Context(), saved.Name, io.Discard, false); !errors.As(err, new(*MissingError)) {
		t.Fatalf("Export() = %v", err)
	}
	if err := copyOf(t, copies, source, saved.Kept); err != nil {
		t.Fatal(err)
	}
	if isWhole, err := copies.IsWhole(saved.Name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
}

func TestACopyLeavesRoomOnTheComputer(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	directory := filepath.Join(t.TempDir(), "copies")
	copies := openVault(t, directory)
	copies.reserve = leastCopyReserve
	source := &vaultSource{vault: place.vault}
	for number := range 4 {
		place.addFile(t, strings.Repeat(night(number).String(), 1000))
		if err := copyOf(t, copies, source, place.keep(t, night(number), "").Kept); err != nil {
			t.Fatal(err)
		}
	}
	large := strings.Repeat("large", 200_000)
	place.addFile(t, large)
	last := place.keep(t, night(4), "")
	copies.measure = fakeDisk{free: func() int64 {
		kept, err := copies.List(night(4))
		if err != nil {
			t.Error(err)
		}
		return leastCopyReserve + last.Size + int64(4-len(kept))*600_000
	}}.measure
	if err := copyOf(t, copies, source, last.Kept); err != nil {
		t.Fatal(err)
	}
	if kept, err := copies.List(night(4)); err != nil || len(kept) != 3 || kept[0].Name != last.Name {
		t.Fatalf("kept %v, %v", kept, err)
	}

	place.addFile(t, "one more")
	copies.measure = fakeDisk{free: func() int64 { return leastCopyReserve - 1 }}.measure
	if err := copyOf(t, copies, source, place.keep(t, night(5), "").Kept); !errors.As(err, new(*NoRoomError)) {
		t.Fatalf("Copy() = %v", err)
	}
	if kept, err := copies.List(night(5)); err != nil || len(kept) != leastKept {
		t.Fatalf("kept %v, %v", kept, err)
	}
	for _, path := range []string{directory, filepath.Join(directory, contentsFolder), filepath.Join(directory, last.Name)} {
		if information, err := os.Stat(path); err != nil || information.Mode().Perm()&0o077 != 0 {
			t.Fatalf("%s has the mode %v, %v", path, information.Mode(), err)
		}
	}
}

func TestCopyingVictim(t *testing.T) {
	place := Place{FilesDir: os.Getenv(victimSource)}
	if place.FilesDir == "" {
		t.Skip("only runs as a process that another test kills")
	}
	source := &vaultSource{vault: openVault(t, HubVault(place.FilesDir)), slow: true}
	kept, err := source.vault.List(night(1))
	if err != nil {
		t.Fatal(err)
	}
	if err := copyOf(t, openVault(t, "."), source, kept[0]); err != nil {
		t.Fatal(err)
	}
}

func TestAComputerThatDiesWhileItCopiesGoesOnLater(t *testing.T) {
	t.Parallel()
	place := newKeptPlace(t)
	var total int64
	for number := range 6 {
		content := strings.Repeat(night(number).String(), 20_000)
		total += int64(len(content))
		place.addFile(t, content)
	}
	saved := place.keep(t, savedAt, "")
	directory := filepath.Join(t.TempDir(), "copies")
	copies := openVault(t, directory)
	stored := func() (size int64) {
		for _, folder := range []string{directory, filepath.Join(directory, contentsFolder)} {
			entries, err := os.ReadDir(folder)
			if err != nil {
				t.Fatal(err)
			}
			for _, entry := range entries {
				if information, err := entry.Info(); err == nil && information.Mode().IsRegular() {
					size += information.Size()
				}
			}
		}
		return size
	}
	deaths := 0
	for {
		victim := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCopyingVictim$")
		victim.Dir = directory
		victim.Env = append(os.Environ(), victimSource+"="+place.FilesDir)
		if err := victim.Start(); err != nil {
			t.Fatal(err)
		}
		enough := stored() + total/5
		for deadline := time.Now().Add(until.Patience()); stored() < min(enough, total) && time.Now().Before(deadline); {
			time.Sleep(time.Millisecond)
		}
		if err := victim.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		_ = victim.Wait()
		if stored() >= total || deaths > 20 {
			break
		}
		deaths++
		if kept, err := copies.List(savedAt); err != nil || len(kept) != 0 {
			t.Fatalf("an unfinished copy counts: %v, %v", kept, err)
		}
	}
	if deaths < 2 {
		t.Fatalf("the process died only %d times before it had everything", deaths)
	}
	source := &vaultSource{vault: place.vault}
	if err := copyOf(t, copies, source, saved.Kept); err != nil {
		t.Fatal(err)
	}
	if isWhole, err := copies.IsWhole(saved.Name); !isWhole || err != nil {
		t.Fatalf("IsWhole() = %v, %v", isWhole, err)
	}
	if damaged, err := copies.ExamineContents(t.Context(), always); err != nil || len(damaged) > 0 {
		t.Fatalf("damaged %q, %v", damaged, err)
	}
}
