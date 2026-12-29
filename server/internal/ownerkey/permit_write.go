package ownerkey

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
)

var ErrNeedsAdministrator = errors.New("only an administrator can do this, so put sudo in front of it")

func (p Place) MayChange() error {
	if p.User != 0 {
		return ErrNeedsAdministrator
	}
	return nil
}

func (p Place) AllowedBefore(action string) ([]PublicKey, error) {
	if err := p.MayChange(); err != nil {
		return nil, err
	}
	kept, err := p.trusted()
	if err == nil {
		var keys []PublicKey
		if keys, err = kept.keysFor(action); err == nil {
			return keys, nil
		}
	}
	if errors.Is(err, ErrNotAllowed) {
		return nil, nil
	}
	return nil, err
}

func (p Place) Allow(key PublicKey, action string) error {
	if err := p.MayChange(); err != nil {
		return err
	}
	kept, err := p.trusted()
	if err != nil && !errors.Is(err, ErrNotAllowed) {
		return err
	}
	at := slices.IndexFunc(kept.Keys, func(permit Permit) bool { return bytes.Equal(permit.Key, key.encoded) })
	if at < 0 {
		kept.Keys = append(kept.Keys, Permit{Key: key.Encoded()})
		at = len(kept.Keys) - 1
	}
	if !slices.Contains(kept.Keys[at].For, action) {
		kept.Keys[at].For = append(kept.Keys[at].For, action)
	}
	return p.write(kept)
}

func (p Place) ForgetAll() error {
	if err := p.MayChange(); err != nil {
		return err
	}
	if err := os.Remove(p.File); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", p.File, err)
	}
	return nil
}

func (p Place) Forget(action string) error {
	if err := p.MayChange(); err != nil {
		return err
	}
	kept, err := p.trusted()
	if errors.Is(err, ErrNotAllowed) {
		return nil
	}
	if err != nil {
		return err
	}
	var left permits
	for _, permit := range kept.Keys {
		permit.For = slices.DeleteFunc(permit.For, func(allowed string) bool { return allowed == action })
		if len(permit.For) > 0 {
			left.Keys = append(left.Keys, permit)
		}
	}
	if len(left.Keys) == 0 {
		return p.ForgetAll()
	}
	return p.write(left)
}

func (p Place) write(kept permits) (err error) {
	content, err := json.MarshalIndent(kept, "", "  ")
	if err != nil {
		return fmt.Errorf("write the keys: %w", err)
	}
	folder := filepath.Dir(p.File)
	if err := makeReadable(folder); err != nil {
		return fmt.Errorf("make %s: %w", folder, err)
	}
	next, err := os.CreateTemp(folder, "new-*.json")
	if err != nil {
		return fmt.Errorf("write in %s: %w", folder, err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, next.Close(), os.Remove(next.Name()))
		}
	}()
	if _, err := next.Write(append(content, '\n')); err != nil {
		return fmt.Errorf("write %s: %w", next.Name(), err)
	}
	if err := errors.Join(next.Chmod(fileMode), next.Sync()); err != nil {
		return fmt.Errorf("keep %s: %w", next.Name(), err)
	}
	if err := errors.Join(next.Close(), os.Rename(next.Name(), p.File)); err != nil {
		return fmt.Errorf("keep %s: %w", p.File, err)
	}
	return nil
}

func makeReadable(folder string) error {
	if err := os.MkdirAll(folder, newFolderMode); err != nil {
		return err
	}
	made, err := os.OpenRoot(folder)
	if err != nil {
		return err
	}
	return errors.Join(made.Chmod(".", folderMode), made.Close())
}
