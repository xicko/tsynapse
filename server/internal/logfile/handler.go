package logfile

import (
	"io"
	"io/fs"
	"log/slog"
	"os"
	"strings"
)

func NewHandler(output io.Writer, level slog.Leveler) slog.Handler {
	return slog.NewJSONHandler(output, &slog.HandlerOptions{Level: level, ReplaceAttr: hidePaths})
}

func hidePaths(_ []string, attribute slog.Attr) slog.Attr {
	if err, isError := attribute.Value.Any().(error); isError {
		return slog.String(attribute.Key, Say(err))
	}
	return attribute
}

type placed interface {
	Error() string
	WithoutPath() string
}

func Say(err error) string {
	return sayWithoutPaths(err.Error(), err)
}

func sayWithoutPaths(said string, part any) string {
	switch found := part.(type) {
	case *fs.PathError:
		said = strings.ReplaceAll(said, found.Error(), found.Op+": "+found.Err.Error())
	case *os.LinkError:
		said = strings.ReplaceAll(said, found.Error(), found.Op+": "+found.Err.Error())
	case placed:
		said = strings.ReplaceAll(said, found.Error(), found.WithoutPath())
	}
	switch wrapping := part.(type) {
	case interface{ Unwrap() error }:
		return sayWithoutPaths(said, wrapping.Unwrap())
	case interface{ Unwrap() []error }:
		for _, inner := range wrapping.Unwrap() {
			said = sayWithoutPaths(said, inner)
		}
	}
	return said
}
