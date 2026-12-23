package terminal

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	mostFolders    = 50
	mostEntries    = 5_000
	entriesAtOnce  = 500
	folderPatience = 2 * time.Second
	longestPrefix  = 1_000
)

func completeFolder(ctx context.Context, body json.RawMessage) (nodelink.TerminalFolderList, error) {
	var request nodelink.TerminalFolders
	if err := json.Unmarshal(body, &request); err != nil || len(request.Prefix) > longestPrefix {
		return nodelink.TerminalFolderList{}, nodelink.Errorf(nodelink.CodeInvalid, "the start of the folder is not valid")
	}
	account, err := user.Current()
	if err != nil {
		return nodelink.TerminalFolderList{}, fmt.Errorf("find the account of this node: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, folderPatience)
	defer cancel()
	answers := make(chan nodelink.TerminalFolderList, 1)
	go func() { answers <- foldersBelow(ctx, account.HomeDir, request.Prefix) }()
	select {
	case answer := <-answers:
		return answer, nil
	case <-ctx.Done():
		return nodelink.TerminalFolderList{}, nodelink.Errorf(nodelink.CodeUnavailable, "this folder answers too slowly")
	}
}

func foldersBelow(ctx context.Context, home, prefix string) nodelink.TerminalFolderList {
	shown, start := splitPrefix(prefix)
	folder := shown
	if rest, atHome := strings.CutPrefix(shown, "~"); atHome {
		folder = filepath.Join(home, rest)
	}
	if !filepath.IsAbs(folder) {
		folder = filepath.Join(home, folder)
	}
	names, complete := matchingFolders(ctx, folder, start)
	answer := nodelink.TerminalFolderList{Folders: []string{}, Complete: complete && len(names) <= mostFolders}
	for _, name := range names[:min(len(names), mostFolders)] {
		answer.Folders = append(answer.Folders, shown+name)
	}
	return answer
}

func splitPrefix(prefix string) (folder, start string) {
	if prefix == "~" {
		return "~" + string(filepath.Separator), ""
	}
	for index := len(prefix) - 1; index >= 0; index-- {
		if os.IsPathSeparator(prefix[index]) {
			return prefix[:index+1], prefix[index+1:]
		}
	}
	return "~" + string(filepath.Separator), prefix
}

func matchingFolders(ctx context.Context, folder, start string) (names []string, complete bool) {
	root, err := os.OpenRoot(folder)
	if err != nil {
		return nil, true
	}
	defer func() { _ = root.Close() }()
	opened, err := root.Open(".")
	if err != nil {
		return nil, true
	}
	defer func() { _ = opened.Close() }()
	start = strings.ToLower(start)
	for read := 0; read < mostEntries && ctx.Err() == nil; {
		entries, err := opened.ReadDir(entriesAtOnce)
		read += len(entries)
		for _, entry := range entries {
			if startsWith(entry.Name(), start) && leadsToFolder(folder, entry) {
				names = append(names, entry.Name())
			}
		}
		if err != nil {
			slices.SortFunc(names, func(left, right string) int { return strings.Compare(strings.ToLower(left), strings.ToLower(right)) })
			return names, errors.Is(err, io.EOF)
		}
	}
	slices.Sort(names)
	return names, false
}

func startsWith(name, start string) bool {
	if strings.HasPrefix(name, ".") && !strings.HasPrefix(start, ".") {
		return false
	}
	return strings.HasPrefix(strings.ToLower(name), start)
}

func leadsToFolder(folder string, entry fs.DirEntry) bool {
	if entry.Type()&fs.ModeSymlink == 0 {
		return entry.IsDir()
	}
	return isDirectory(filepath.Join(folder, entry.Name()))
}
