package coretest

import (
	"context"
	"sync"

	"github.com/xicko/tsynapse/server/internal/core"
)

type Files struct {
	mutex  sync.Mutex
	copies []core.Copy
	Sent   map[core.SentFile]core.StoredFile
}

func (f *Files) Keep(_ context.Context, wanted core.Copy) (core.StoredFile, error) {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	for _, known := range f.copies {
		if string(known.SHA256) == string(wanted.SHA256) {
			return core.StoredFile{ID: known.ContentID, Name: known.Name, WasThere: true}, nil
		}
	}
	f.copies = append(f.copies, wanted)
	return core.StoredFile{ID: wanted.ContentID, Name: wanted.Name}, nil
}

func (f *Files) FindSent(_ context.Context, sent core.SentFile) (found core.StoredFile, isThere bool, err error) {
	found, isThere = f.Sent[sent]
	return found, isThere, nil
}

func (f *Files) Copies() []core.Copy {
	f.mutex.Lock()
	defer f.mutex.Unlock()
	return append([]core.Copy(nil), f.copies...)
}
