package tsync

import (
	"context"
	"errors"
	"io"
)

var (
	ErrGone        = errors.New("the content is gone")
	ErrOutside     = errors.New("the path leads outside the storage folder")
	ErrNotAFile    = errors.New("the path is not a file")
	ErrUnreadable  = errors.New("the content cannot be read")
	ErrNoStorage   = errors.New("the storage folder cannot be opened")
	ErrNoSupabase  = errors.New("the content is on Supabase: set TSYN_IMPORT_SUPABASE_URL and TSYN_IMPORT_SUPABASE_SECRET_KEY to import it")
	ErrRefused     = errors.New("supabase refused the key")
	ErrUnavailable = errors.New("supabase did not send the content")
	ErrUnknown     = errors.New("tsync does not say where the content is")

	ContentProblems = []error{
		ErrGone, ErrOutside, ErrNotAFile, ErrUnreadable, ErrNoStorage, ErrNoSupabase, ErrRefused, ErrUnavailable, ErrUnknown,
	}
)

type Store interface {
	Open(ctx context.Context, file File) (io.ReadCloser, error)
}

type Stores struct {
	Host     Store
	Supabase Store
}

func (s Stores) Open(ctx context.Context, file File) (io.ReadCloser, error) {
	switch file.StoredIn {
	case OnHost:
		return s.Host.Open(ctx, file)
	case OnSupabase:
		if s.Supabase == nil {
			return nil, ErrNoSupabase
		}
		return s.Supabase.Open(ctx, file)
	default:
		return nil, ErrUnknown
	}
}
