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
	"sync"

	"github.com/xicko/tsynapse/server/internal/node/git"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const clonesNow = "a project is cloned to this computer"

type cloning struct {
	mutex   sync.Mutex
	folders []string

	placing sync.Mutex
	parents map[string]string
}

func (c *cloning) begin(folder string) (end func()) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	c.folders = append(c.folders, folder)
	return func() {
		c.placing.Lock()
		defer c.placing.Unlock()
		c.mutex.Lock()
		defer c.mutex.Unlock()
		if index := slices.Index(c.folders, folder); index >= 0 {
			c.folders = slices.Delete(c.folders, index, index+1)
		}
		if len(c.folders) == 0 {
			c.parents = nil
		}
	}
}

func (c *cloning) now() []string {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	return slices.Clone(c.folders)
}

func (e *Executor) clone(ctx context.Context, body json.RawMessage, _ *nodelink.Stream) (any, error) {
	var asked nodelink.AgentClone
	if err := json.Unmarshal(body, &asked); err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "the folder is not valid")
	}
	sources, err := git.SourcesOf(asked.Address)
	if err != nil {
		return nil, nodelink.Errorf(nodelink.CodeInvalid, "%s is not the address of a repository", asked.Address)
	}
	return e.cloneFrom(ctx, asked, sources)
}

func (e *Executor) cloneFrom(ctx context.Context, asked nodelink.AgentClone, sources []string) (nodelink.AgentFolderMade, error) {
	none := nodelink.AgentFolderMade{}
	name, err := newFolderName(asked.Folder)
	if err != nil {
		return none, err
	}
	defer e.clones.begin(name)()
	ctx, cancel := within(ctx, nodelink.LongestClone)
	defer cancel()
	program, err := e.git(ctx)
	if err != nil {
		return none, nodelink.Errorf(nodelink.CodeNotFound, "Git is not installed on this computer")
	}
	_, _ = e.openFolders()
	roots := e.allowed()
	above, made, err := e.placeClone(ctx, program, roots, asked.Folder)
	if err != nil {
		return none, err
	}
	if err := program.Clone(ctx, above, name, sources); err != nil {
		e.logger.Warn("clone a repository", "folder", made, "error", err)
		e.removeHalf(above, name)
		e.clones.giveUp(filepath.Dir(asked.Folder))
		return none, whyNotCloned(asked.Address, err)
	}
	e.repositories.forget()
	return nodelink.AgentFolderMade{Folder: made}, nil
}

func (e *Executor) placeClone(ctx context.Context, program git.Program, roots []string, folder string) (above, made string, err error) {
	e.clones.placing.Lock()
	defer e.clones.placing.Unlock()
	defer func() {
		if err != nil {
			e.clones.removeParents(filepath.Dir(folder))
		}
	}()
	if err := e.clones.makeParents(roots, filepath.Dir(folder)); err != nil {
		return "", "", err
	}
	if above, err = allowedDirectory(roots, filepath.Dir(folder)); err != nil {
		return "", "", err
	}
	if err := liesInNoRepository(ctx, program, above); err != nil {
		return "", "", err
	}
	made, err = makeBelow(roots, above, filepath.Base(folder))
	return above, made, err
}

func (c *cloning) makeParents(roots []string, above string) error {
	index := slices.IndexFunc(roots, func(root string) bool { return contains(root, above) })
	if index < 0 {
		return nil
	}
	between, err := filepath.Rel(roots[index], above)
	if err != nil || between == "." {
		return nil
	}
	parts := strings.Split(between, string(filepath.Separator))
	for _, part := range parts {
		if !isFolderName(part) {
			return nodelink.Errorf(nodelink.CodeInvalid, "a new folder cannot be called %s", part)
		}
	}
	root, err := os.OpenRoot(roots[index])
	if err != nil {
		return nodelink.Errorf(nodelink.CodeInvalid, "%s cannot be opened", roots[index])
	}
	defer func() { _ = root.Close() }()
	for count := range parts {
		parent := filepath.Join(parts[:count+1]...)
		switch err := root.Mkdir(parent, newFolderMode); {
		case err == nil:
			if c.parents == nil {
				c.parents = map[string]string{}
			}
			c.parents[filepath.Join(roots[index], parent)] = roots[index]
		case errors.Is(err, fs.ErrExist):
		case errors.Is(err, fs.ErrPermission):
			return nodelink.Errorf(nodelink.CodeForbidden, "tsynapse may not write in %s", roots[index])
		default:
			return nodelink.Errorf(nodelink.CodeInvalid, "the folder %s could not be made", above)
		}
	}
	return nil
}

func (c *cloning) giveUp(above string) {
	c.placing.Lock()
	defer c.placing.Unlock()
	c.removeParents(above)
}

func (c *cloning) removeParents(above string) {
	for {
		root, isMade := c.parents[above]
		if !isMade || removeEmpty(root, above) != nil {
			return
		}
		delete(c.parents, above)
		above = filepath.Dir(above)
	}
}

func removeEmpty(inside, folder string) error {
	name, err := filepath.Rel(inside, folder)
	if err != nil {
		return err
	}
	root, err := os.OpenRoot(inside)
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	details, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !details.IsDir() {
		return fs.ErrExist
	}
	return root.Remove(name)
}

func (e *Executor) removeHalf(above, name string) {
	root, err := os.OpenRoot(above)
	if err == nil {
		defer func() { _ = root.Close() }()
		err = root.RemoveAll(name)
	}
	if err != nil {
		e.logger.Warn("remove a half clone", "folder", filepath.Join(above, name), "error", err)
	}
}

func whyNotCloned(address string, err error) error {
	host, _, _ := strings.Cut(address, "/")
	refused, isRefused := errors.AsType[*git.RefusedError](err)
	switch {
	case errors.Is(err, git.ErrSignedOut), errors.Is(err, git.ErrLoginWaits), errors.Is(err, git.ErrUnknownHost):
		return nodelink.Errorf(nodelink.CodeForbidden, "Git on this computer has no login for %s", host)
	case errors.Is(err, git.ErrUnreachable):
		return nodelink.Errorf(nodelink.CodeUnavailable, "this computer cannot reach %s", host)
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return nodelink.Errorf(nodelink.CodeUnavailable, "the clone was not finished in time")
	case isRefused && refused.Reason != "":
		return nodelink.Errorf(nodelink.CodeInvalid, "%s says: %s", host, refused.Reason)
	default:
		return nodelink.Errorf(nodelink.CodeInternal, "Git could not clone the repository")
	}
}
