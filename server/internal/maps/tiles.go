package maps

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/httperror"
)

const (
	basePath       = "/api/v1"
	mostLines      = 8
	largestTile    = 8 << 20
	styleFresh     = 6 * time.Hour
	browserKeeps   = "private, max-age=2592000"
	browserRenews  = "private, max-age=3600"
	compressedWith = "gzip"
)

var (
	documents = regexp.MustCompile(`^(styles/(liberty|positron|bright|dark|fiord)|planet)$`)
	pieces    = regexp.MustCompile(`^(planet/\d{8}_\d{6}_pt/\d{1,2}/\d{1,7}/\d{1,7}\.pbf|natural_earth/ne2sr/\d{1,2}/\d{1,7}/\d{1,7}\.png|fonts/[A-Za-z][A-Za-z0-9 ,-]{0,150}/\d{1,5}-\d{1,5}\.pbf|sprites/ofm_f384/ofm(@[23]x)?\.(json|png))$`)

	kindsOfFiles = map[string]string{".pbf": "application/x-protobuf", ".png": "image/png", ".json": "application/json", "": "application/json"}
	gzipped      = []byte{0x1f, 0x8b}
)

func (s *Service) serveTiles(response http.ResponseWriter, request *http.Request) {
	name, err := url.PathUnescape(chi.URLParam(request, "*"))
	isDocument := documents.MatchString(name)
	if err != nil || !isDocument && !pieces.MatchString(name) {
		httperror.WriteFor(response, request, http.StatusNotFound, "the map has no such part")
		return
	}
	content, err := s.piece(request.Context(), name, isDocument)
	if err != nil {
		if request.Context().Err() == nil {
			s.dependencies.Logger.Warn("a part of the map did not arrive", "error", err)
		}
		httperror.WriteFor(response, request, http.StatusBadGateway, "the map server does not answer. Try again later")
		return
	}
	header := response.Header()
	header.Set("Cache-Control", browserKeeps)
	if isDocument {
		content = bytes.ReplaceAll(content, []byte(tilesHost+"/"), []byte(ownAddress(request)+basePath+tilesPath))
		header.Set("Cache-Control", browserRenews)
	}
	header.Set("Content-Type", kindsOfFiles[path.Ext(name)])
	header.Set("X-Content-Type-Options", "nosniff")
	if bytes.HasPrefix(content, gzipped) {
		header.Add("Vary", "Accept-Encoding")
		if strings.Contains(request.Header.Get("Accept-Encoding"), compressedWith) {
			header.Set("Content-Encoding", compressedWith)
		} else if content, err = unpacked(content); err != nil {
			httperror.WriteFor(response, request, http.StatusBadGateway, "the map server does not answer. Try again later")
			return
		}
	}
	http.ServeContent(response, request, "", time.Time{}, bytes.NewReader(content))
}

func ownAddress(request *http.Request) string {
	scheme := "http"
	if request.TLS != nil || request.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return scheme + "://" + request.Host
}

func (s *Service) piece(ctx context.Context, name string, isDocument bool) ([]byte, error) {
	kept, isFresh := s.kept.find(name, isDocument)
	if isFresh {
		return kept, nil
	}
	fetched := s.fetching.DoChan(name, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 2*answersWithin)
		defer cancel()
		select {
		case s.lines <- struct{}{}:
			defer func() { <-s.lines }()
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		content, err := s.fetchPiece(ctx, name)
		if err != nil {
			return nil, err
		}
		if err := s.kept.keep(name, content); err != nil {
			s.dependencies.Logger.Warn("a part of the map was not kept", "error", err)
		}
		return content, nil
	})
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case done := <-fetched:
		if content, isContent := done.Val.([]byte); isContent {
			return content, nil
		}
		if kept != nil {
			return kept, nil
		}
		return nil, done.Err
	}
}

func (s *Service) fetchPiece(ctx context.Context, name string) ([]byte, error) {
	address := s.tilesFrom + (&url.URL{Path: "/" + name}).EscapedPath()
	status, content, err := s.fetch(ctx, address, http.Header{"Accept-Encoding": {compressedWith}}, largestTile)
	switch {
	case err != nil:
		return nil, err
	case status != http.StatusOK:
		return nil, fmt.Errorf("%w with %d", errStatus, status)
	case !bytes.HasPrefix(content, gzipped) || strings.HasSuffix(name, ".pbf"):
		return content, nil
	default:
		return unpacked(content)
	}
}

func unpacked(content []byte) ([]byte, error) {
	reader, err := gzip.NewReader(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("unpack a part of the map: %w", err)
	}
	plain, err := io.ReadAll(io.LimitReader(reader, 4*largestTile+1))
	if err != nil {
		return nil, fmt.Errorf("unpack a part of the map: %w", err)
	}
	if len(plain) > 4*largestTile {
		return nil, errLarge
	}
	return plain, nil
}
