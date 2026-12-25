package filesearch

import (
	"context"
	"net/http"
	"time"

	"github.com/danielgtaylor/huma/v2"
	"github.com/go-chi/chi/v5"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/identity"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	tag      = "files"
	patience = 10 * time.Second
)

type FileSearchInput struct {
	NodeID string `query:"nodeId" required:"true" minLength:"1" maxLength:"64" doc:"The computer to ask. Ask each computer on its own, so that a slow one holds nobody up"`
	Query  string `query:"query" required:"true" minLength:"2" maxLength:"200" doc:"Parts of a file name. Every word must be in the name, in any order"`
}

type FoundFile struct {
	Path      string     `json:"path"`
	Name      string     `json:"name"`
	Folder    string     `json:"folder" doc:"The folder that holds it"`
	IsFolder  bool       `json:"isFolder"`
	SizeBytes *int64     `json:"sizeBytes,omitempty" doc:"Absent for a folder, and when the computer may not look at the file"`
	ChangedAt *time.Time `json:"changedAt,omitempty" doc:"Absent when the computer may not look at the file"`
}

type FileSearch struct {
	Items    []FoundFile `json:"items" nullable:"false" doc:"Exact names first, then names that begin with the words, then the others. The last changed comes first among equals"`
	Source   string      `json:"source,omitempty" enum:"spotlight,windows_search,locate,walk" doc:"Who knew the files: the index of macOS, the index of Windows, which covers only some folders, the list of Linux, which is made once a day, or a short walk through the home folder"`
	Complete bool        `json:"complete" doc:"False when there are more, or when the computer could not look everywhere it wanted to"`
	Outdated bool        `json:"outdated,omitempty" doc:"True when tsynapse on that computer is too old to search"`
}

type Service struct {
	nodes core.Nodes
}

func New(dependencies core.Dependencies) *Service {
	return &Service{nodes: dependencies.Nodes}
}

func (s *Service) Run(context.Context) error { return nil }

func (s *Service) Register(api huma.API, _ chi.Router) {
	huma.Register(api, core.Operation("search-files", http.MethodGet, "/file-search", tag, "Search one computer for files by name", http.StatusOK), s.search)
}

func (s *Service) search(ctx context.Context, input *FileSearchInput) (*core.Output[FileSearch], error) {
	caller, found := identity.FromContext(ctx)
	if !found {
		return nil, huma.Error401Unauthorized("the caller is unknown")
	}
	if caller.Login == "" {
		return nil, huma.Error403Forbidden("the files of a computer belong to a person, and this device has no login")
	}
	ctx, cancel := context.WithTimeout(ctx, patience)
	defer cancel()
	var answer nodelink.FoundFiles
	err := s.nodes.Call(ctx, input.NodeID, nodelink.MethodFileSearch, nodelink.FileSearch{Query: input.Query}, &answer)
	if nodelink.HasCode(err, nodelink.CodeUnknownMethod) {
		return &core.Output[FileSearch]{Body: FileSearch{Items: []FoundFile{}, Outdated: true}}, nil
	}
	if err != nil {
		return nil, core.NodeError(err)
	}
	result := FileSearch{Items: []FoundFile{}, Source: string(answer.Source), Complete: answer.Complete && len(answer.Files) <= nodelink.MostFoundFiles}
	for _, file := range answer.Files[:min(len(answer.Files), nodelink.MostFoundFiles)] {
		result.Items = append(result.Items, describe(file))
	}
	return &core.Output[FileSearch]{Body: result}, nil
}

func describe(file nodelink.FoundFile) FoundFile {
	described := FoundFile{Path: file.Path, Name: file.Name, Folder: file.Folder, IsFolder: file.IsFolder}
	if !file.ChangedAt.IsZero() {
		described.ChangedAt = &file.ChangedAt
		if !file.IsFolder {
			described.SizeBytes = &file.SizeBytes
		}
	}
	return described
}
