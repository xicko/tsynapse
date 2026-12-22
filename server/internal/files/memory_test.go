package files

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"runtime"
	"testing"
)

type sequence struct {
	next byte
}

func (s *sequence) Read(target []byte) (int, error) {
	for index := range target {
		target[index] = s.next
		s.next += 31
	}
	return len(target), nil
}

func TestLargeUploadStaysOutOfMemory(t *testing.T) {
	const size, limit = 256 << 20, 24 << 20
	h := newHarness(t)
	expected := sha256.New()
	copyExactly(t, expected, &sequence{}, size)
	upload := h.create(map[string]any{"name": "large", "sizeBytes": size, "sha256": hex.EncodeToString(expected.Sum(nil))})

	source := &sequence{}
	before := allocated()
	for offset := int64(0); offset < size; offset += maxChunk {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodPatch, h.url+"/uploads/"+upload.ID, io.LimitReader(source, maxChunk))
		if err != nil {
			t.Fatal(err)
		}
		request.ContentLength = maxChunk
		request.Header.Set("Content-Type", chunkType)
		request.Header.Set("Upload-Offset", fmt.Sprint(offset))
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusNoContent {
			t.Fatalf("the chunk at %d answered %d", offset, response.StatusCode)
		}
	}
	if used := allocated() - before; used > limit {
		t.Fatalf("the upload allocated %d MiB, want at most %d", used>>20, limit>>20)
	}

	before = allocated()
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, h.url+"/files/"+upload.ID+"/content", nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	downloaded := sha256.New()
	copyExactly(t, downloaded, response.Body, size)
	if used := allocated() - before; used > limit {
		t.Fatalf("the download allocated %d MiB, want at most %d", used>>20, limit>>20)
	}
	if hex.EncodeToString(downloaded.Sum(nil)) != hex.EncodeToString(expected.Sum(nil)) {
		t.Fatal("the content changed on the way")
	}
}

func copyExactly(t *testing.T, target hash.Hash, source io.Reader, size int64) {
	t.Helper()
	if copied, err := io.CopyN(target, source, size); err != nil {
		t.Fatalf("copied %d bytes: %v", copied, err)
	}
}

func allocated() uint64 {
	var statistics runtime.MemStats
	runtime.ReadMemStats(&statistics)
	return statistics.TotalAlloc
}
