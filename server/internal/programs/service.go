package programs

import (
	"context"
	"errors"
	"io/fs"
	"net/http"
	"os"
	"slices"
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
	described, err := s.manifest()
	if err != nil {
		return nil, problem(err)
	}
	return &core.Output[ProgramList]{Body: ProgramList{
		Version:   described.Version,
		Items:     append([]Program{}, described.Programs...),
		Statement: described.Statement,
		Signature: described.Signature,
	}}, nil
}

func (s *Service) download(_ context.Context, input *ProgramInput) (*huma.StreamResponse, error) {
	folder, described, err := s.open()
	if err != nil {
		return nil, problem(err)
	}
	defer func() { _ = folder.Close() }()
	index := slices.IndexFunc(described.Programs, func(program Program) bool { return program.Name == input.Name })
	if index < 0 {
		return nil, huma.Error404NotFound("this hub has no such program")
	}
	program := described.Programs[index]
	file, err := folder.Open(program.Name)
	if err != nil {
		return nil, problem(err)
	}
	return &huma.StreamResponse{Body: func(ctx huma.Context) { serve(ctx, program, file) }}, nil
}

func serve(ctx huma.Context, program Program, file *os.File) {
	defer func() { _ = file.Close() }()
	request, response := humachi.Unwrap(ctx)
	header := response.Header()
	header.Set("Content-Type", "application/octet-stream")
	header.Set("Content-Disposition", `attachment; filename="`+program.Name+`"`)
	header.Set("X-Content-Type-Options", "nosniff")
	header.Set("ETag", `"`+program.SHA256+`"`)
	connection := http.NewResponseController(response)
	_ = connection.SetWriteDeadline(time.Now().Add(longestDownload))
	defer func() { _ = connection.SetWriteDeadline(time.Time{}) }()
	http.ServeContent(response, request, program.Name, time.Time{}, file)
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
