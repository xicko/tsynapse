package maps

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	folderOfTiles = ".map"
	largestCache  = 100 << 20
	cacheAfterCut = 80 << 20
	keptFor       = 30 * 24 * time.Hour
	touchedEvery  = time.Hour
	unfinished    = ".part"
	folderMode    = 0o700
	fileMode      = 0o600
)

type cache struct {
	folder string
	now    func() time.Time

	mutex sync.Mutex
	root  *os.Root
	size  int64
}

func newCache(filesDir string, now func() time.Time) *cache {
	if filesDir == "" {
		return &cache{now: now}
	}
	return &cache{folder: filepath.Join(filesDir, folderOfTiles), now: now}
}

func (c *cache) find(name string, renews bool) (content []byte, isFresh bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.open() != nil {
		return nil, false
	}
	file := fileOf(name)
	about, err := c.root.Stat(file)
	if err != nil {
		return nil, false
	}
	age := c.now().Sub(about.ModTime()).Abs()
	content, err = c.root.ReadFile(file)
	if err != nil || age > keptFor {
		return nil, false
	}
	if !renews && age > touchedEvery {
		_ = c.root.Chtimes(file, c.now(), c.now())
	}
	return content, !renews || age < styleFresh
}

func (c *cache) keep(name string, content []byte) error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.folder == "" {
		return nil
	}
	if err := c.open(); err != nil {
		return err
	}
	file := fileOf(name)
	if before, err := c.root.Stat(file); err == nil {
		c.size -= before.Size()
	}
	if err := errors.Join(c.root.WriteFile(file+unfinished, content, fileMode), c.root.Rename(file+unfinished, file), c.root.Chtimes(file, c.now(), c.now())); err != nil {
		return fmt.Errorf("keep a part of the map: %w", err)
	}
	if c.size += int64(len(content)); c.size <= largestCache {
		return nil
	}
	return c.cut()
}

func (c *cache) tidy() error {
	c.mutex.Lock()
	defer c.mutex.Unlock()
	if c.folder == "" {
		return nil
	}
	if _, err := os.Stat(c.folder); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err := c.open(); err != nil {
		return err
	}
	return c.cut()
}

func (c *cache) open() error {
	if c.root != nil {
		return nil
	}
	if c.folder == "" {
		return fs.ErrNotExist
	}
	if err := os.MkdirAll(c.folder, folderMode); err != nil {
		return fmt.Errorf("create the folder of the map: %w", err)
	}
	root, err := os.OpenRoot(c.folder)
	if err != nil {
		return fmt.Errorf("open the folder of the map: %w", err)
	}
	c.root = root
	return c.cut()
}

func (c *cache) cut() error {
	entries, err := fs.ReadDir(c.root.FS(), ".")
	if err != nil {
		return fmt.Errorf("list the kept parts of the map: %w", err)
	}
	c.size = 0
	files := make([]fs.FileInfo, 0, len(entries))
	for _, entry := range entries {
		if about, err := entry.Info(); err == nil {
			files, c.size = append(files, about), c.size+about.Size()
		}
	}
	slices.SortFunc(files, func(one, other fs.FileInfo) int {
		return cmp.Or(one.ModTime().Compare(other.ModTime()), cmp.Compare(one.Name(), other.Name()))
	})
	isFull := c.size > largestCache
	for _, about := range files {
		isOld := c.now().Sub(about.ModTime()) > keptFor || filepath.Ext(about.Name()) == unfinished
		if !isOld && (!isFull || c.size <= cacheAfterCut) {
			continue
		}
		if err := c.root.Remove(about.Name()); err != nil {
			return fmt.Errorf("remove a part of the map: %w", err)
		}
		c.size -= about.Size()
	}
	return nil
}

func fileOf(name string) string {
	sum := sha256.Sum256([]byte(name))
	return hex.EncodeToString(sum[:])
}
