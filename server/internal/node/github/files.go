package github

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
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
	address := fmt.Sprintf("repos/%s/%s/pulls/%s/files?per_page=%d", url.PathEscape(repository.Owner), url.PathEscape(repository.Name), strconv.FormatInt(number, 10), MostFiles)
	output, err := p.run(asking(ctx, p.path, address, "--hostname", host, "--method", "GET"), ctx.Err, strings.NewReader(""))
	if err != nil {
		return nil, err
	}
	var files []File
	if err := json.Unmarshal(output, &files); err != nil {
		return nil, refusalIn(output, err)
	}
	return files, nil
}

func refusalIn(output []byte, unread error) error {
	var refusal struct {
		Status string `json:"status"`
	}
	if err := json.Unmarshal(output, &refusal); err != nil {
		return errors.Join(ErrUnreachable, unread)
	}
	switch {
	case refusal.Status == badLogin:
		return ErrSignedOut
	case slices.Contains([]string{"403", "404"}, refusal.Status):
		return ErrNoAccess
	default:
		return ErrUnreachable
	}
}
