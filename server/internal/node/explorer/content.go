package explorer

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"golang.org/x/sync/semaphore"

	"github.com/xicko/tsynapse/server/internal/node"
	"github.com/xicko/tsynapse/server/internal/node/private"
	"github.com/xicko/tsynapse/server/internal/nodelink"
	"github.com/xicko/tsynapse/server/internal/picture"
)

const (
	startBytes     = 512
	mostSending    = 16
	drawnAtOnce    = 2
	largestDrawn   = 32 << 20
	ticketsPath    = "/explorer/tickets/"
	contentOfAFile = "application/octet-stream"
)

var drawing = semaphore.NewWeighted(drawnAtOnce)

func (c computer) openFile(ctx context.Context, spot nodelink.ExplorerSpot) (*os.File, fs.FileInfo, error) {
	at, full, err := c.locate(ctx, spot)
	if err != nil {
		return nil, nil, err
	}
	real, err := c.follow(at, full)
	if err != nil {
		return nil, nil, err
	}
	if details, err := os.Lstat(real); err != nil {
		return nil, nil, err
	} else if !details.Mode().IsRegular() {
		return nil, nil, errNoFile
	}
	folder, err := os.OpenRoot(filepath.Dir(real))
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = folder.Close() }()
	opened, err := folder.Open(filepath.Base(real))
	if err != nil {
		return nil, nil, err
	}
	details, err := opened.Stat()
	if err == nil && !details.Mode().IsRegular() {
		err = errNoFile
	}
	if err != nil {
		return nil, nil, errors.Join(err, opened.Close())
	}
	return opened, details, nil
}

func versionOf(details fs.FileInfo) string {
	return shortSum("%d %d %d", details.Size(), details.ModTime().UnixNano(), numberOf(details))
}

func shortSum(format string, facts ...any) string {
	sum := sha256.Sum256(fmt.Appendf(nil, format, facts...))
	return base64.RawURLEncoding.EncodeToString(sum[:16])
}

func (c computer) describeFile(ctx context.Context, spot nodelink.ExplorerSpot) (nodelink.ExplorerOpened, error) {
	opened, details, err := c.openFile(ctx, spot)
	if err != nil {
		return nodelink.ExplorerOpened{}, err
	}
	defer func() { _ = opened.Close() }()
	start := make([]byte, startBytes)
	read, err := io.ReadFull(opened, start)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nodelink.ExplorerOpened{}, err
	}
	name := nodelink.ShownExplorerName(filepath.Base(spot.Path))
	return nodelink.ExplorerOpened{Name: name, SizeBytes: details.Size(), Version: versionOf(details), Start: start[:read], IsPrivate: private.IsPrivate(opened.Name())}, nil
}

func (e *Executor) read(ctx context.Context, asked nodelink.ExplorerRead) (any, error) {
	if asked.Offset < 0 || asked.Length < 1 || asked.Ticket == "" || strings.Contains(asked.Ticket, "/") {
		return nil, errInvalid
	}
	if at, isIn, err := e.archivist().enter(ctx, asked.ExplorerSpot, false, listPatience); err != nil {
		return nil, err
	} else if isIn {
		content, err := at.openPart(ctx, asked)
		if err != nil {
			return nil, err
		}
		return struct{}{}, e.sender.send(content, content, asked)
	}
	if isServer(asked.PlaceID) {
		return struct{}{}, e.readServer(ctx, asked)
	}
	opened, err := through(ctx, asked.ExplorerSpot, diskPatience, func() (*os.File, error) {
		opened, details, err := e.computer.openFile(ctx, asked.ExplorerSpot)
		if err == nil && (versionOf(details) != asked.Version || details.Size()-asked.Offset < asked.Length) {
			return nil, errors.Join(errChanged, opened.Close())
		}
		return opened, err
	})
	if err != nil {
		return nil, err
	}
	return struct{}{}, e.sender.send(opened, io.NewSectionReader(opened, asked.Offset, asked.Length), asked)
}

type sender struct {
	post    func(ctx context.Context, call node.Call) (*http.Response, error)
	logger  *slog.Logger
	life    context.Context
	stop    context.CancelFunc
	running sync.WaitGroup

	mutex sync.Mutex
	count int
}

func newSender(post func(ctx context.Context, call node.Call) (*http.Response, error), logger *slog.Logger) *sender {
	life, stop := context.WithCancel(context.Background())
	return &sender{post: post, logger: logger, life: life, stop: stop}
}

func (s *sender) isBusy() bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.count > 0
}

func (s *sender) enter(change int) bool {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	if s.count+change > mostSending || change > 0 && s.life.Err() != nil {
		return false
	}
	s.count += change
	return true
}

func (s *sender) send(content io.Closer, body io.Reader, asked nodelink.ExplorerRead) error {
	if !s.enter(1) {
		return errors.Join(errBusy, content.Close())
	}
	s.running.Go(func() {
		defer s.enter(-1)
		defer func() { _ = content.Close() }()
		answer, err := s.post(s.life, node.Call{
			Method: http.MethodPost,
			Path:   ticketsPath + asked.Ticket,
			Header: http.Header{"Content-Type": {contentOfAFile}},
			Body:   body,
			Length: asked.Length,
		})
		if err == nil {
			err = answer.Body.Close()
		}
		if err != nil {
			s.logger.Debug("a file was not read to its end", "reason", err)
		}
	})
	return nil
}

func (s *sender) close() {
	s.stop()
	s.running.Wait()
}

func isDrawable(name string, size int64) bool {
	return size > 0 && size <= largestDrawn && slices.Contains(picture.Types, mime.TypeByExtension(strings.ToLower(filepath.Ext(name))))
}

func (e *Executor) thumbnail(ctx context.Context, spot nodelink.ExplorerSpot) (any, error) {
	return throughPictures(ctx, spot, func(ctx context.Context) (nodelink.ExplorerThumbnail, error) {
		at, isIn, err := e.archivist().enter(ctx, spot, false, listPatience)
		switch {
		case err != nil:
			return nodelink.ExplorerThumbnail{}, err
		case isIn:
			return at.draw(ctx)
		case isServer(spot.PlaceID):
			return nodelink.ExplorerThumbnail{}, errNoDrawing
		default:
			return e.computer.draw(ctx, spot)
		}
	})
}

func (c computer) draw(ctx context.Context, spot nodelink.ExplorerSpot) (nodelink.ExplorerThumbnail, error) {
	opened, details, err := c.openFile(ctx, spot)
	if err != nil {
		return nodelink.ExplorerThumbnail{}, err
	}
	defer func() { _ = opened.Close() }()
	if !isDrawable(spot.Path, details.Size()) {
		return nodelink.ExplorerThumbnail{}, errNoDrawing
	}
	drawn, err := drawnFrom(ctx, opened)
	return nodelink.ExplorerThumbnail{JPEG: drawn, IsPrivate: private.IsPrivate(opened.Name())}, err
}

func drawnFrom(ctx context.Context, opened io.Reader) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(opened, largestDrawn))
	if err != nil {
		return nil, err
	}
	if err := drawing.Acquire(ctx, 1); err != nil {
		return nil, errSlow
	}
	defer drawing.Release(1)
	drawn, err := picture.Shrink(bytes.NewReader(content), int64(len(content)), http.DetectContentType(content))
	if err != nil {
		return nil, errNoDrawing
	}
	return drawn, nil
}
