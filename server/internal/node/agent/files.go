package agent

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/filelist"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	filesPatience = 8 * time.Second
	mostFiles     = 50
	queryLimit    = 200
)

type folderFiles struct {
	entries  []fileEntry
	complete bool
}

type fileEntry struct {
	path  string
	lower string
	name  int
}

func (e *Executor) files(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var request nodelink.AgentFilesWanted
	if err := json.Unmarshal(body, &request); err != nil || len(request.Query) > queryLimit {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the search for files is not valid")
	}
	directory, err := e.openDirectory(request.Directory)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, filesPatience)
	defer cancel()
	listed, err := e.listed.of(ctx, directory)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeUnavailable, "the folder of this session answers too slowly")
	}
	folder, err := os.OpenRoot(directory)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "the folder of this session cannot be opened")
	}
	defer func() { _ = folder.Close() }()
	answer := nodelink.AgentFiles{Files: []nodelink.AgentFile{}, Complete: listed.complete}
	wanted := min(max(request.Limit, 1), mostFiles)
	for _, found := range listed.match(request.Query) {
		details, err := folder.Stat(filepath.FromSlash(found))
		if err != nil || details.IsDir() {
			continue
		}
		answer.Files = append(answer.Files, nodelink.AgentFile{Path: found, Insert: mention(request.Provider, found)})
		if len(answer.Files) == wanted {
			break
		}
	}
	return answer, nil
}

func (e *Executor) listFiles(ctx context.Context, directory string) folderFiles {
	program, err := e.git(ctx)
	if err != nil {
		return indexed(filelist.Of(ctx, nil, directory))
	}
	return indexed(filelist.Of(ctx, program.Files, directory))
}

func indexed(found filelist.Found) folderFiles {
	files := folderFiles{complete: found.Complete, entries: make([]fileEntry, 0, len(found.Paths))}
	for _, file := range found.Paths {
		if strings.ContainsFunc(file, isUnfit) {
			continue
		}
		lower := strings.ToLower(file)
		files.entries = append(files.entries, fileEntry{path: file, lower: lower, name: strings.LastIndexByte(lower, '/') + 1})
	}
	return files
}

func isUnfit(character rune) bool {
	return character == '\n' || character == '\t' || character == '"' || character == '�' || isHidden(character)
}

func (f folderFiles) match(query string) []string {
	query = strings.ToLower(strings.TrimPrefix(filepath.ToSlash(query), "./"))
	type hit struct {
		path string
		rank int
	}
	var hits []hit
	for _, entry := range f.entries {
		if rank, matches := entry.rank(query); matches {
			hits = append(hits, hit{path: entry.path, rank: rank})
		}
	}
	slices.SortFunc(hits, func(left, right hit) int {
		return cmp.Or(cmp.Compare(left.rank, right.rank), cmp.Compare(len(left.path), len(right.path)), cmp.Compare(left.path, right.path))
	})
	paths := make([]string, 0, len(hits))
	for _, found := range hits {
		paths = append(paths, found.path)
	}
	return paths
}

func (e fileEntry) rank(query string) (rank int, matches bool) {
	if query == "" {
		return strings.Count(e.lower, "/"), true
	}
	name := e.lower[e.name:]
	place := strings.Index(name, query)
	switch {
	case name == query:
		return 0, true
	case place == 0:
		return 1, true
	case place > 0 && strings.ContainsRune("._- ", rune(name[place-1])):
		return 2, true
	case place > 0:
		return 3, true
	case strings.Contains(e.lower, query):
		return 4, true
	case hasInOrder(name, query):
		return 5, true
	default:
		return 6, hasInOrder(e.lower, query)
	}
}

func hasInOrder(text, wanted string) bool {
	for _, character := range wanted {
		_, rest, found := strings.Cut(text, string(character))
		if !found {
			return false
		}
		text = rest
	}
	return true
}

func mention(provider, file string) string {
	needsQuotes := strings.ContainsAny(path.Clean(file), " '()[]{}&;$`!*?<>|#,\\")
	switch {
	case provider == claudeName && needsQuotes:
		return `@"` + file + `"`
	case provider == claudeName:
		return "@" + file
	case needsQuotes:
		return "`" + file + "`"
	default:
		return file
	}
}
