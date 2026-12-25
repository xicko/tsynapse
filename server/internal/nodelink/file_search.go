package nodelink

import "time"

const MethodFileSearch = "terminal.searchFiles"

const (
	ShortestFileSearch = 2
	LongestFileSearch  = 200
	MostFoundFiles     = 100
)

type FileSource string

const (
	SourceSpotlight     FileSource = "spotlight"
	SourceWindowsSearch FileSource = "windows_search"
	SourceLocate        FileSource = "locate"
	SourceWalk          FileSource = "walk"
)

type FileSearch struct {
	Query string `json:"query"`
}

type FoundFile struct {
	Path      string    `json:"path"`
	Name      string    `json:"name"`
	Folder    string    `json:"folder"`
	IsFolder  bool      `json:"isFolder,omitempty"`
	SizeBytes int64     `json:"sizeBytes,omitempty"`
	ChangedAt time.Time `json:"changedAt"`
}

type FoundFiles struct {
	Files    []FoundFile `json:"files"`
	Source   FileSource  `json:"source"`
	Complete bool        `json:"complete"`
}
