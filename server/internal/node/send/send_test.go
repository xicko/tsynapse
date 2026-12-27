package send

import (
	"bytes"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/xicko/tsynapse/server/internal/config"
)

func TestAFileArrivesWhole(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	content := someContent(4500)
	way, err := newSender(t, hub).Send(t.Context(), Parcel{Path: write(t, content), Keep: 48 * time.Hour})
	if way != Through || err != nil {
		t.Fatalf("Send() = %q, %v", way, err)
	}
	found := hub.only()
	if !bytes.Equal(found.content.Bytes(), content) {
		t.Fatal("something else arrived")
	}
	if about := found.about; about["name"] != "report.pdf" || about["mediaType"] != "application/pdf" || about["keepSeconds"] != 172800.0 || about["recipientId"] != nil {
		t.Fatalf("the hub was told %v", about)
	}
	if hub.appends != 5 {
		t.Fatalf("the file came in %d parts, the hub takes 1000 bytes at once", hub.appends)
	}
}

func TestALinkToAnotherFolderIsFollowed(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	content := someContent(300)
	link := filepath.Join(t.TempDir(), "latest.pdf")
	if err := os.Symlink(write(t, content), link); err != nil {
		t.Skip("this computer makes no links", err)
	}
	if _, err := newSender(t, hub).Send(t.Context(), Parcel{Path: link}); err != nil {
		t.Fatal(err)
	}
	if found := hub.only(); !bytes.Equal(found.content.Bytes(), content) || found.about["name"] != "latest.pdf" {
		t.Fatalf("the hub was told %v", found.about)
	}
}

func TestAnEmptyFileArrives(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	way, err := newSender(t, hub).Send(t.Context(), Parcel{Path: write(t, nil), Recipient: Recipient{ID: thisComputer}})
	if way != Through || err != nil || hub.appends != 0 {
		t.Fatalf("Send() = %q, %v after %d parts", way, err, hub.appends)
	}
	hub.only()
}

func TestAnInterruptedFileGoesOnWhereItStopped(t *testing.T) {
	t.Parallel()
	for name, interruption := range map[string]func(count int) (int64, int){
		"the connection breaks after a part arrived": func(count int) (int64, int) {
			if count%2 == 0 {
				return 300, http.StatusBadGateway
			}
			return 1000, 0
		},
		"the last answer is lost": func(count int) (int64, int) {
			if count == 5 {
				return 1000, http.StatusBadGateway
			}
			return 1000, 0
		},
		"the hub stops for a while": func(count int) (int64, int) {
			if count > 1 && count < 6 {
				return 0, http.StatusServiceUnavailable
			}
			return 1000, 0
		},
		"the hub forgets the upload": func(count int) (int64, int) {
			if count == 3 {
				return 0, http.StatusNotFound
			}
			return 1000, 0
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			hub := newStorage(t)
			hub.append = interruption
			content := someContent(4500)
			way, err := newSender(t, hub).Send(t.Context(), Parcel{Path: write(t, content)})
			if way != Through || err != nil {
				t.Fatalf("Send() = %q, %v", way, err)
			}
			if !bytes.Equal(hub.only().content.Bytes(), content) {
				t.Fatal("something else arrived")
			}
		})
	}
}

func TestTheSameCommandGoesOnAndIsNotRepeated(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	hub.append = func(count int) (int64, int) {
		if count == 3 {
			return 0, http.StatusInsufficientStorage
		}
		return 1000, 0
	}
	content := someContent(4500)
	parcel := Parcel{Path: write(t, content)}
	sender := newSender(t, hub)
	if _, err := sender.Send(t.Context(), parcel); !isRefusal(err, http.StatusInsufficientStorage) {
		t.Fatalf("a full hub gives %v", err)
	}
	if arrived := hub.only().ReceivedBytes; arrived != 2000 {
		t.Fatalf("%d bytes arrived", arrived)
	}
	if way, err := sender.Send(t.Context(), parcel); way != Through || err != nil {
		t.Fatalf("the second command gives %q, %v", way, err)
	}
	if !bytes.Equal(hub.only().content.Bytes(), content) {
		t.Fatal("something else arrived")
	}
	if way, err := sender.Send(t.Context(), parcel); way != Earlier || err != nil {
		t.Fatalf("the third command gives %q, %v", way, err)
	}
	parcel.Again = true
	if way, err := sender.Send(t.Context(), parcel); way != Through || err != nil || len(hub.uploads) != 2 {
		t.Fatalf("again gives %q, %v and %d uploads", way, err, len(hub.uploads))
	}
}

func TestAFileThatChangesIsNotSent(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	path := write(t, someContent(4500))
	hub.append = func(count int) (int64, int) {
		if count == 2 {
			if err := os.Truncate(path, 1200); err != nil {
				t.Error(err)
			}
			return 0, http.StatusServiceUnavailable
		}
		return 1000, 0
	}
	if _, err := newSender(t, hub).Send(t.Context(), Parcel{Path: path}); !errors.Is(err, ErrChanged) {
		t.Fatalf("Send() = %v", err)
	}
}

func TestPatienceEnds(t *testing.T) {
	t.Parallel()
	hub := newStorage(t)
	hub.refuse["POST /api/v1/uploads"] = http.StatusServiceUnavailable
	sender := newSender(t, hub)
	var told []error
	sender.options.Wait = func(cause error) { told = append(told, cause) }
	_, err := sender.Send(t.Context(), Parcel{Path: write(t, someContent(10))})
	if !isRefusal(err, http.StatusServiceUnavailable) || !strings.Contains(err.Error(), "gave up after") {
		t.Fatalf("Send() = %v", err)
	}
	if len(told) != 1 {
		t.Fatalf("the owner was told %d times", len(told))
	}
}

func TestOneThingIsToldAtATime(t *testing.T) {
	t.Parallel()
	told := 0
	sender, err := New(Options{
		Settings: config.Node{HubURL: "http://hub.test"},
		Report:   func(Progress) { told++ },
		Wait:     func(error) { told++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	const times = 100
	var telling sync.WaitGroup
	for range times {
		telling.Go(func() { sender.options.Report(Progress{}) })
		telling.Go(func() { sender.options.Wait(ErrChanged) })
	}
	telling.Wait()
	if told != 2*times {
		t.Fatalf("told %d times, want %d", told, 2*times)
	}
}

func TestWhatIsNoFileIsRefused(t *testing.T) {
	t.Parallel()
	sender := newSender(t, newStorage(t))
	if _, err := sender.Send(t.Context(), Parcel{Path: filepath.Join(t.TempDir(), "gone.pdf")}); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("a file that is gone gives %v", err)
	}
	for path, reason := range map[string]string{t.TempDir(): "is a folder", os.DevNull: "is not a normal file"} {
		if _, err := sender.Send(t.Context(), Parcel{Path: path}); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s gives %v", path, err)
		}
	}
	if _, err := sender.Send(t.Context(), Parcel{Path: write(t, nil), Name: strings.Repeat("a", 256)}); err == nil {
		t.Error("a long name was taken")
	}
}
