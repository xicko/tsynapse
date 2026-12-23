package tsync

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func storage(t *testing.T) string {
	t.Helper()
	outside := t.TempDir()
	folder := filepath.Join(outside, "storage")
	if err := os.MkdirAll(filepath.Join(folder, "folder"), 0o700); err != nil {
		t.Fatal(err)
	}
	for path, content := range map[string]string{
		filepath.Join(outside, "secret.txt"):       "secret",
		filepath.Join(folder, "kept.txt"):          "kept",
		filepath.Join(folder, "folder", "in.txt"):  "inside",
		filepath.Join(folder, "unreadable.txt"):    "unreadable",
		filepath.Join(folder, "secret.txt.backup"): "backup",
	} {
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return folder
}

func TestTheStorageFolderGivesOnlyItsOwnFiles(t *testing.T) {
	folder := storage(t)
	link := func(target, name string) {
		if err := os.Symlink(target, filepath.Join(folder, name)); err != nil {
			t.Skipf("links cannot be made here: %v", err)
		}
	}
	link(filepath.Join("..", "secret.txt"), "link.txt")
	link("..", "parent")
	link("kept.txt", "inner.txt")
	for name, given := range map[string]struct {
		path string
		want string
		err  error
	}{
		"a file":                   {"kept.txt", "kept", nil},
		"a file in a folder":       {"folder/in.txt", "inside", nil},
		"a leading slash":          {"/kept.txt", "kept", nil},
		"a way back inside":        {"folder/../kept.txt", "kept", nil},
		"a file that is gone":      {"gone.txt", "", ErrGone},
		"the parent":               {"../secret.txt", "", ErrOutside},
		"the parent after a slash": {"/../secret.txt", "", ErrOutside},
		"the parent from a folder": {"folder/../../secret.txt", "", ErrOutside},
		"a full path":              {filepath.Join(filepath.Dir(folder), "secret.txt"), "", ErrGone},
		"a link to the outside":    {"link.txt", "", ErrNotAFile},
		"a link to the inside":     {"inner.txt", "", ErrNotAFile},
		"through a linked folder":  {"parent/secret.txt", "", ErrOutside},
		"a folder":                 {"folder", "", ErrNotAFile},
		"the storage itself":       {".", "", ErrNotAFile},
		"no path":                  {"", "", ErrNotAFile},
		"a zero byte":              {"kept.txt\x00.png", "", ErrOutside},
		"a very long path":         {strings.Repeat("a", 5000), "", ErrUnreadable},
	} {
		t.Run(name, func(t *testing.T) {
			content, err := Folder{Path: folder}.Open(t.Context(), File{Path: given.path})
			if !errors.Is(err, given.err) {
				t.Fatalf("Open() = %v, want %v", err, given.err)
			}
			if err != nil {
				return
			}
			got, readErr := io.ReadAll(content)
			if closeErr := content.Close(); string(got) != given.want || readErr != nil || closeErr != nil {
				t.Fatalf("read %q, %v, %v, want %q", got, readErr, closeErr, given.want)
			}
		})
	}
	if _, err := (Folder{Path: filepath.Join(folder, "nowhere")}).Open(t.Context(), File{Path: "kept.txt"}); !errors.Is(err, ErrNoStorage) {
		t.Fatalf("Open() = %v, want ErrNoStorage", err)
	}
}

func TestAFileOfTheStorageFolderCannotBeWritten(t *testing.T) {
	content, err := Folder{Path: storage(t)}.Open(t.Context(), File{Path: "kept.txt"})
	if err != nil {
		t.Fatal(err)
	}
	defer content.Close()
	writer, isWriter := content.(io.Writer)
	if !isWriter {
		return
	}
	if _, err := writer.Write([]byte("x")); err == nil {
		t.Fatal("the file of tsync could be written")
	}
}

func TestSupabaseIsOnlyRead(t *testing.T) {
	const key = "key-for-the-test"
	requests := []string{}
	server := httptest.NewServer(http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		requests = append(requests, request.Method+" "+request.URL.EscapedPath())
		if request.Header.Get("apikey") != key || request.Header.Get("Authorization") != "Bearer "+key {
			http.Error(response, "no", http.StatusUnauthorized)
			return
		}
		switch strings.TrimPrefix(request.URL.Path, "/storage/v1/object/bucket/") {
		case "a b.txt":
			_, _ = io.WriteString(response, "content")
		case "gone":
			response.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(response, `{"statusCode":"404","error":"not_found","message":"Object not found"}`)
		case "refused":
			response.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(response, `{"statusCode":"403","error":"Unauthorized","message":"jwt malformed"}`)
		case "odd":
			http.Error(response, "not json", http.StatusBadRequest)
		case "moved":
			http.Redirect(response, request, "/storage/v1/object/bucket/a%20b.txt", http.StatusFound)
		default:
			http.Error(response, "broken", http.StatusBadGateway)
		}
	}))
	defer server.Close()
	bucket, err := NewBucket(server.URL+"/", key)
	if err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]error{
		"a b.txt": nil, "gone": ErrGone, "refused": ErrRefused, "odd": ErrUnavailable, "moved": ErrUnavailable, "broken": ErrUnavailable,
		"../other/x": ErrOutside, "": ErrOutside, "a//b": ErrOutside, "./a": ErrOutside, `..\x`: ErrOutside,
	} {
		content, err := bucket.Open(t.Context(), File{Bucket: "bucket", Path: path})
		if !errors.Is(err, want) {
			t.Errorf("Open(%q) = %v, want %v", path, err, want)
		}
		if err == nil {
			got, readErr := io.ReadAll(content)
			if closeErr := content.Close(); string(got) != "content" || readErr != nil || closeErr != nil {
				t.Errorf("read %q, %v, %v", got, readErr, closeErr)
			}
		}
	}
	if _, err := bucket.Open(t.Context(), File{Bucket: "..", Path: "x"}); !errors.Is(err, ErrOutside) {
		t.Errorf("a bucket named .. gave %v", err)
	}
	if len(requests) != 6 {
		t.Errorf("the server saw %v", requests)
	}
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodHead} {
		request, err := http.NewRequestWithContext(t.Context(), method, server.URL, http.NoBody)
		if err != nil {
			t.Fatal(err)
		}
		if response, err := bucket.client.Do(request); err == nil {
			t.Errorf("a %s request was sent: %v", method, response.Body.Close())
		}
	}
	if len(requests) != 6 {
		t.Errorf("a request that writes arrived: %v", requests)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := bucket.Open(ctx, File{Bucket: "bucket", Path: "a b.txt"}); !errors.Is(err, context.Canceled) {
		t.Errorf("Open() = %v after a cancellation", err)
	}
}

func TestTheAddressOfSupabase(t *testing.T) {
	for address, valid := range map[string]bool{
		"https://name.supabase.co": true, "http://127.0.0.1:54321": true, "http://name.supabase.co": false,
		"http://localhost.example": false, "name.supabase.co": false, "": false, "https://": false, "https://key@name.supabase.co": false,
		"ftp://127.0.0.1": false,
	} {
		if _, err := NewBucket(address, "key"); (err == nil) != valid {
			t.Errorf("NewBucket(%q) = %v", address, err)
		}
	}
}

func TestAFileWithoutAKnownPlace(t *testing.T) {
	stores := Stores{Host: Folder{Path: storage(t)}}
	for place, want := range map[string]error{OnSupabase: ErrNoSupabase, "": ErrUnknown, "elsewhere": ErrUnknown, OnHost: nil} {
		content, err := stores.Open(t.Context(), File{StoredIn: place, Path: "kept.txt"})
		if !errors.Is(err, want) {
			t.Errorf("Open(%q) = %v, want %v", place, err, want)
		}
		if err == nil {
			err = content.Close()
		}
		if err != nil && want == nil {
			t.Error(err)
		}
	}
}
