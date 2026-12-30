package explorer

import (
	"errors"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/xicko/tsynapse/server/internal/filename"
	"github.com/xicko/tsynapse/server/internal/node/servers"
	"github.com/xicko/tsynapse/server/internal/nodelink"
)

const mostNamesTried = 50

func (r remote) newName(asked string) (string, error) {
	return newNameWhere(asked, r.canSay)
}

func (r remote) canSay(name string) bool {
	return r.isPossible(name) && servers.IsSpeakable(name)
}

func (r remote) wantFree(folder, name, before string) error {
	if !strings.EqualFold(name, before) {
		_, err := r.Look(path.Join(folder, name))
		if err == nil {
			return errExists
		}
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	found, err := r.List(r.ctx, folder)
	if err == nil && slices.ContainsFunc(found, func(one fs.FileInfo) bool { return one.Name() == name }) {
		return errExists
	}
	return err
}

func (r remote) told(full string) (nodelink.ExplorerEntry, error) {
	details, err := r.Look(full)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	entry := remoteEntry(details)
	if entry.Kind == kindLink {
		entry.LeadsTo = leadsTo(r.Follow(full))
	}
	return entry, nil
}

func (r remote) makeFolder(asked nodelink.ExplorerNamed) (nodelink.ExplorerEntry, error) {
	name, err := r.newName(asked.Name)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	full, err := r.locate(asked.ExplorerSpot)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	folder, err := r.follow(full)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if details, err := r.Follow(folder); err != nil {
		return nodelink.ExplorerEntry{}, err
	} else if !details.IsDir() {
		return nodelink.ExplorerEntry{}, errNoFolder
	}
	if err := r.wantFree(folder, name, ""); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if err := r.MakeFolder(path.Join(folder, name)); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	return r.told(path.Join(folder, name))
}

func (r remote) rename(asked nodelink.ExplorerNamed, kept []string) (nodelink.ExplorerEntry, error) {
	name, err := r.newName(asked.Name)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if asked.Path == "" {
		return nodelink.ExplorerEntry{}, errBadName
	}
	full, err := r.locate(asked.ExplorerSpot)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	real, err := r.reach(full)
	if err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if _, err := r.Look(real); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if err := r.refuseOwn(real); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if err := r.refuseKept(real, kept); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	folder := path.Dir(real)
	if err := r.wantFree(folder, name, path.Base(real)); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	if err := r.renameIn(folder, path.Base(real), name); err != nil {
		return nodelink.ExplorerEntry{}, err
	}
	return r.told(path.Join(folder, name))
}

func (r remote) renameIn(folder, from, to string) error {
	before, after := path.Join(folder, from), path.Join(folder, to)
	err := r.Rename(before, after)
	if err == nil || !strings.EqualFold(from, to) || errors.Is(err, servers.ErrUnreachable) {
		return err
	}
	between, notFree := r.freeNameFor(folder, to)
	if notFree != nil || r.Rename(before, between) != nil {
		return err
	}
	if err := r.Rename(between, after); err != nil {
		return errors.Join(err, r.Rename(between, before))
	}
	return nil
}

func (r remote) freeNameFor(folder, name string) (string, error) {
	for number := 2; number <= mostNamesTried; number++ {
		full := path.Join(folder, filename.Numbered(name, number))
		if _, err := r.Look(full); errors.Is(err, fs.ErrNotExist) {
			return full, nil
		} else if err != nil {
			return "", err
		}
	}
	return "", errExists
}

func (r remote) refuseKept(real string, kept []string) error {
	above := strings.TrimSuffix(real, "/") + "/"
	for _, folder := range kept {
		folder = path.Join("/", filepath.ToSlash(folder))
		if length := len(above); len(folder)+1 < length || !strings.EqualFold((folder + "/")[:length], above) {
			continue
		}
		if _, err := r.Look(folder); err == nil {
			return errHoldsOurs
		} else if stateOf(err) != "" {
			return err
		}
	}
	return nil
}

func (r remote) refuseOwn(folder string) error {
	var unknown error
	holds := holdsSettings(func(name string) (fs.FileInfo, error) {
		details, err := r.Look(path.Join(folder, name))
		if stateOf(err) != "" {
			unknown = err
		}
		return details, err
	})
	if holds {
		return errOwnFolder
	}
	return unknown
}

func (r remote) isOnlyTheWay(folder string) bool {
	return r.System() == servers.AnySystem && folder != r.Root() && strings.HasPrefix(r.Root(), strings.TrimSuffix(folder, "/")+"/")
}
