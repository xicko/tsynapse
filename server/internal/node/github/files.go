package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
)

const (
	MostFiles = 100

	emptyFile = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
)

type File struct {
	Status  string `json:"status"`
	Path    string `json:"filename"`
	From    string `json:"previous_filename"`
	Added   int64  `json:"additions"`
	Removed int64  `json:"deletions"`
	Patch   string `json:"patch"`
	Content string `json:"sha"`
}

func (f File) IsBinary() bool {
	return f.Patch == "" && f.Added+f.Removed == 0 && f.Content != emptyFile && (f.Status == "added" || f.Status == "modified" || f.Status == "removed")
}

func (p Program) Files(ctx context.Context, repository Repository, number int64) ([]File, error) {
	address := pathOf(repository) + fmt.Sprintf("/pulls/%d/files?per_page=%d", number, MostFiles)
	output, err := p.run(asking(ctx, p.path, address, "--hostname", host, "--method", http.MethodGet), ctx.Err, strings.NewReader(""))
	if err != nil {
		return nil, err
	}
	var files []File
	if err := json.Unmarshal(output, &files); err != nil {
		return nil, errors.Join(refusalIn(output), err)
	}
	return files, nil
}
