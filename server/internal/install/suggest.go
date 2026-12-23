package install

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/xicko/tsynapse/server/internal/node/repositories"
)

const searchTime = 2 * time.Second

func (c Computer) missingRoots() error {
	needed := "agent needs the folders where agents may work: --agent-roots /path/to/code"
	folder, count := c.folderOfRepositories()
	if count == 0 {
		return errors.New(needed)
	}
	return fmt.Errorf("%s. There are %d Git repositories in %s, so this may be the one: --agent-roots %q", needed, count, folder, folder)
}

func (c Computer) folderOfRepositories() (folder string, count int) {
	ctx, cancel := context.WithTimeout(context.Background(), searchTime)
	defer cancel()
	found := repositories.Find(ctx, []string{c.home}, repositories.Usual()).Repositories
	counts := map[string]int{}
	for _, repository := range found {
		for parent := filepath.Dir(repository.Path); len(parent) > len(c.home); parent = filepath.Dir(parent) {
			counts[parent]++
		}
	}
	for parent, inside := range counts {
		if inside*2 > len(found) && len(parent) > len(folder) {
			folder, count = parent, inside
		}
	}
	if count == 0 {
		return "", 0
	}
	return "~/" + strings.TrimPrefix(filepath.ToSlash(folder[len(c.home):]), "/"), count
}
