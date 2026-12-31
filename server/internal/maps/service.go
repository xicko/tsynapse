package maps

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/url"
	"time"

	"golang.org/x/sync/singleflight"
	"golang.org/x/time/rate"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
)

const (
	userAgent      = "tsynapse"
	tilesHost      = "https://tiles.openfreemap.org"
	answersWithin  = 20 * time.Second
	waitsForTurn   = 10 * time.Second
	largestAnswer  = 16 << 20
	rememberedFor  = 24 * time.Hour
	mostRemembered = 200
	tidiedEvery    = 24 * time.Hour
)

var (
	errBusy   = huma.Error503ServiceUnavailable("the map servers are asked at most once a second. Try again in a moment")
	errSilent = huma.NewError(http.StatusBadGateway, "the map server does not answer. Try again later")

	errStatus = errors.New("the map server refused")
	errLarge  = errors.New("the answer of the map server is too large")
)

type Service struct {
	dependencies core.Dependencies
	client       *http.Client
	tilesFrom    string
	places       *asked[MapPlaceList]
	routes       *asked[road]
	kept         *cache
	fetching     singleflight.Group
	lines        chan struct{}
}

type asked[Answer any] struct {
	turns *rate.Limiter
	known *remembered[Answer]
}

func newAsked[Answer any](now func() time.Time) *asked[Answer] {
	return &asked[Answer]{turns: rate.NewLimiter(rate.Every(time.Second), 1), known: newRemembered[Answer](now)}
}

func New(dependencies core.Dependencies) *Service {
	return &Service{
		dependencies: dependencies,
		client:       &http.Client{Timeout: answersWithin, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		tilesFrom:    tilesHost,
		places:       newAsked[MapPlaceList](dependencies.Now),
		routes:       newAsked[road](dependencies.Now),
		kept:         newCache(dependencies.Config.FilesDir, dependencies.Now),
		lines:        make(chan struct{}, mostLines),
	}
}

func (s *Service) Run(ctx context.Context) error {
	ticker := time.NewTicker(tidiedEvery)
	defer ticker.Stop()
	for {
		if err := s.kept.tidy(); err != nil {
			s.dependencies.Logger.Warn("remove old parts of the map", "error", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}

func (a *asked[Answer]) ask(ctx context.Context, key string, fetch func(context.Context) (Answer, error)) (Answer, error) {
	if answer, isKnown := a.known.find(key); isKnown {
		return answer, nil
	}
	var none Answer
	waiting, cancel := context.WithTimeout(ctx, waitsForTurn)
	defer cancel()
	if err := a.turns.Wait(waiting); err != nil {
		if ctx.Err() != nil {
			return none, ctx.Err()
		}
		return none, errBusy
	}
	answer, err := fetch(ctx)
	if err == nil {
		a.known.keep(key, answer)
	}
	return answer, err
}

func (s *Service) fetch(ctx context.Context, address string, header http.Header, limit int64) (status int, content []byte, err error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return 0, nil, withoutAddress(err)
	}
	maps.Copy(request.Header, header)
	request.Header.Set("User-Agent", userAgent)
	response, err := s.client.Do(request)
	if err != nil {
		return 0, nil, withoutAddress(err)
	}
	defer func() { _ = response.Body.Close() }()
	content, err = io.ReadAll(io.LimitReader(response.Body, limit+1))
	if err != nil {
		return 0, nil, withoutAddress(err)
	}
	if int64(len(content)) > limit {
		return 0, nil, errLarge
	}
	return response.StatusCode, content, nil
}

func withoutAddress(err error) error {
	if told, isURL := errors.AsType[*url.Error](err); isURL {
		return fmt.Errorf("ask a map server: %w", told.Err)
	}
	return err
}

func (s *Service) ask(ctx context.Context, address string, header http.Header, answer any) (status int, err error) {
	status, content, err := s.fetch(ctx, address, header, largestAnswer)
	if err != nil {
		return 0, s.silent(ctx, err)
	}
	if status != http.StatusOK && status != http.StatusBadRequest {
		return status, s.silent(ctx, fmt.Errorf("%w with %d", errStatus, status))
	}
	if err := json.Unmarshal(content, answer); err != nil {
		return status, s.silent(ctx, errStatus)
	}
	return status, nil
}

func (s *Service) silent(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	s.dependencies.Logger.Warn("a map server does not answer", "error", err)
	return errSilent
}
