package programs

import (
	"context"
	"errors"
	"io/fs"

	"github.com/danielgtaylor/huma/v2"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/release"
)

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

func (s *Service) AndroidApp() (version string, versionCode int64) {
	described, err := s.manifest()
	if err != nil {
		return "", 0
	}
	for _, app := range described.Apps {
		if app.OS == release.Android {
			versionCode = max(versionCode, app.VersionCode)
		}
	}
	return described.Version, versionCode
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
	content, err := wanted.open(directory)
	if err != nil {
		return nil, problem(err)
	}
	return &huma.StreamResponse{Body: func(ctx huma.Context) { wanted.serve(ctx, content) }}, nil
}

func problem(err error) error {
	switch {
	case errors.Is(err, errNone):
		return huma.Error404NotFound("this hub has no programs to give out, start it from a release or set TSYN_PROGRAMS_DIR")
	case errors.Is(err, fs.ErrNotExist):
		return huma.Error503ServiceUnavailable("the programs of this hub are missing", err)
	default:
		return err
	}
}
