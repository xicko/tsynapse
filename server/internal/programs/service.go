package programs

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"

	"github.com/xicko/tsynapse/server/internal/core"
)

const longestDownload = 30 * time.Minute

type Service struct {
	dependencies core.Dependencies
}

func New(dependencies core.Dependencies) *Service {
	return &Service{dependencies: dependencies}
}

func (s *Service) Run(context.Context) error {
	if _, err := s.manifest(); err != nil && !errors.Is(err, errNone) {
		s.dependencies.Logger.Error("no computer can install tsyn from this hub", "error", err)
	}
	return nil
}

func (s *Service) Release() string {
	described, err := s.manifest()
	if err != nil {
		return ""
	}
	return described.Version
}

func (s *Service) list(context.Context, *core.Empty) (*core.Output[ProgramList], error) {
	described, err := s.offer()
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[ProgramList]{Body: ProgramList{
		Version:   described.Version,
		BuiltAt:   described.builtAt,
		Items:     append([]Program{}, described.Programs...),
		Apps:      described.apps(),
		Statement: described.Statement,
		Signature: described.Signature,
		Keys:      described.Keys,
	}}, nil
}

func (s *Service) download(_ context.Context, input *ProgramInput) (*huma.StreamResponse, error) {
	offered, err := s.offer()
	if err != nil {
		return nil, problem(err)
	}
	directory := s.dependencies.Config.ProgramsDir
	wanted, found := offered.fileCalled(input.Name)
	if !found {
		directory = s.dependencies.Config.MacAppsDir
		wanted, found = offered.keptApps.fileCalled(input.Name)
	}
	if !found {
		return nil, huma.Error404NotFound("this hub has no such program")
	}
	content, err := os.OpenInRoot(directory, wanted.name)
	if err != nil {
		return nil, problem(err)
	}
	return &huma.StreamResponse{Body: func(ctx huma.Context) { wanted.serve(ctx, content) }}, nil
}

type file struct {
	name      string
	sha256    string
	mediaType string
}

func (f file) serve(ctx huma.Context, content *os.File) {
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
	http.ServeContent(response, request, f.name, time.Time{}, content)
}

func problem(err error) error {
	switch {
	case errors.Is(err, errNone):
		return huma.Error404NotFound(errNone.Error() + ", start it from a release or set TSYN_PROGRAMS_DIR")
	case errors.Is(err, fs.ErrNotExist):
		return huma.Error503ServiceUnavailable("the programs of this hub are missing", err)
	default:
		return err
	}
}
