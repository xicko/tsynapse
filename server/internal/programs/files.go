package programs

import (
	"compress/gzip"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"

	"github.com/xicko/tsynapse/server/internal/httpx"
)

const (
	packedSuffix    = ".gz"
	longestDownload = 30 * time.Minute
)

type file struct {
	name      string
	sizeBytes int64
	sha256    string
	mediaType string
}

type stored struct {
	*os.File

	isPacked bool
}

func (f file) open(directory string) (stored, error) {
	packed, err := os.OpenInRoot(directory, f.name+packedSuffix)
	if err == nil {
		return stored{File: packed, isPacked: true}, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return stored{}, err
	}
	whole, err := os.OpenInRoot(directory, f.name)
	return stored{File: whole}, err
}

func (f file) serve(ctx huma.Context, content stored) {
	defer func() { _ = content.Close() }()
	request, response := humachi.Unwrap(ctx)
	header := response.Header()
	header.Set("Content-Type", f.mediaType)
	header.Set("Content-Disposition", `attachment; filename="`+f.name+`"`)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", `"`+f.sha256+`"`)
	connection := http.NewResponseController(response)
	_ = connection.SetWriteDeadline(time.Now().Add(longestDownload))
	defer func() { _ = connection.SetWriteDeadline(time.Time{}) }()
	http.ServeContent(response, request, f.name, time.Time{}, f.contentFor(request, header, content))
}

func (f file) contentFor(request *http.Request, header http.Header, content stored) io.ReadSeeker {
	if !content.isPacked {
		return content.File
	}
	header.Set("Vary", "Accept-Encoding")
	asked := request.Header.Get("Range")
	if info, err := content.Stat(); err == nil && asked == "" && httpx.Takes(request, "gzip") {
		header.Set("ETag", `"`+f.sha256+`-gzip"`)
		header.Set("Content-Encoding", "gzip")
		header.Set("Content-Length", strconv.FormatInt(info.Size(), 10))
		return content.File
	}
	if strings.Contains(asked, ",") {
		request.Header.Del("Range")
	}
	return &unpacked{packed: content.File, size: f.sizeBytes}
}

type unpacked struct {
	packed io.ReadSeeker
	size   int64
	wanted int64
	reader *gzip.Reader
	passed int64
}

func (u *unpacked) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += u.wanted
	case io.SeekEnd:
		offset += u.size
	}
	if offset < 0 {
		return 0, errors.New("a program has nothing before its beginning")
	}
	u.wanted = offset
	return offset, nil
}

func (u *unpacked) Read(room []byte) (int, error) {
	if u.reader == nil || u.passed > u.wanted {
		if err := u.beginAgain(); err != nil {
			return 0, err
		}
	}
	skipped, err := io.CopyN(io.Discard, u.reader, u.wanted-u.passed)
	u.passed += skipped
	if err != nil {
		return 0, err
	}
	count, err := u.reader.Read(room)
	u.passed += int64(count)
	u.wanted = u.passed
	return count, err
}

func (u *unpacked) beginAgain() (err error) {
	if _, err = u.packed.Seek(0, io.SeekStart); err != nil {
		return err
	}
	u.passed = 0
	u.reader, err = gzip.NewReader(u.packed)
	return err
}
