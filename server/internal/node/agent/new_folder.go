package agent

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const (
	newFolderPatience = 10 * time.Second
	newFolderMode     = 0o755
	signsInNoName     = `<>:"/\|?*`
)

func (e *Executor) makeFolder(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentNewFolder
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the folder is not valid")
	}
	name, err := newFolderName(asked.Folder)
	if err != nil {
		return nil, err
	}
	ctx, cancel := within(ctx, newFolderPatience)
	defer cancel()
	_, _ = e.openFolders()
	roots := e.allowed()
	above, err := allowedDirectory(roots, filepath.Dir(asked.Folder))
	if err != nil {
		return nil, err
	}
	program, err := e.git(ctx)
	if err != nil && asked.Repository {
		return nil, nodelink.Errorf(nodelink.CodeNotFound, "Git is not installed on this computer")
	}
	if err == nil {
		if err := liesInNoRepository(ctx, program, above); err != nil {
			return nil, err
		}
	}
	made, err := makeBelow(roots, above, name)
	if err != nil {
		return nil, err
	}
	if asked.Repository {
		if err := program.Init(ctx, made); err != nil {
			e.logger.Warn("make a repository in a new folder", "error", err)
			return nil, nodelink.Errorf(nodelink.CodeInternal, "the folder %s was made, but Git could not begin a repository in it", made)
		}
	}
	e.repositories.forget()
	return nodelink.AgentFolderMade{Folder: made}, nil
}

func newFolderName(folder string) (string, error) {
	if !filepath.IsAbs(folder) || filepath.Clean(folder) != folder {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "this is not an absolute path: %s", folder)
	}
	name := filepath.Base(folder)
	if !isFolderName(name) {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "a new folder cannot be called %s", name)
	}
	return name, nil
}

func isFolderName(name string) bool {
	hasOddSign := strings.ContainsFunc(name, func(sign rune) bool {
		return !unicode.IsPrint(sign) || strings.ContainsRune(signsInNoName, sign)
	})
	return filepath.IsLocal(name) && !hasOddSign && !strings.HasPrefix(name, ".") && strings.TrimRight(strings.TrimSpace(name), ".") == name
}

func liesInNoRepository(ctx context.Context, program git.Program, above string) error {
	home, err := program.Home(ctx, above)
	switch {
	case errors.Is(err, git.ErrNoRepository):
		return nil
	case err != nil:
		return nodelink.Errorf(nodelink.CodeUnavailable, "Git cannot read the folder %s", above)
	default:
		return nodelink.Errorf(nodelink.CodeInvalid, "this folder would lie in the repository %s", home.Main)
	}
}

func makeBelow(roots []string, above, name string) (string, error) {
	index := slices.IndexFunc(roots, func(root string) bool { return contains(root, above) })
	if index < 0 {
		return "", nodelink.Errorf(nodelink.CodeForbidden, "%s is outside the folders where agents may work", above)
	}
	between, err := filepath.Rel(roots[index], above)
	if err != nil {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "%s cannot be opened", above)
	}
	if slices.ContainsFunc(strings.Split(between, string(filepath.Separator)), isHiddenPart) {
		return "", nodelink.Errorf(nodelink.CodeForbidden, "no project begins in the hidden folder %s", above)
	}
	made := filepath.Join(above, name)
	root, err := os.OpenRoot(roots[index])
	if err != nil {
		return "", nodelink.Errorf(nodelink.CodeInvalid, "%s cannot be opened", roots[index])
	}
	defer func() { _ = root.Close() }()
	switch err := root.Mkdir(filepath.Join(between, name), newFolderMode); {
	case errors.Is(err, fs.ErrExist):
		return "", nodelink.Errorf(nodelink.CodeInvalid, "there is something at %s already", made)
	case errors.Is(err, fs.ErrPermission):
		return "", nodelink.Errorf(nodelink.CodeForbidden, "tsynapse may not write in %s", above)
	case err != nil:
		return "", nodelink.Errorf(nodelink.CodeInvalid, "the folder %s could not be made", made)
	}
	return made, nil
}

func isHiddenPart(part string) bool {
	return part != "." && strings.HasPrefix(part, ".")
}
