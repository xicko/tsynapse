package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strings"
	"time"
)

const (
	reservedBytes   = 512 << 20
	checkedBytes    = 16 << 20
	leastKept       = 2
	updateProtected = 14 * 24 * time.Hour
	megabyte        = 1 << 20
)

type NoRoomError struct {
	Missing int64
}

func (e *NoRoomError) Error() string {
	return fmt.Sprintf("the disk is too full for a backup, %d MB are missing", (e.Missing+megabyte-1)/megabyte)
}

func (v *Vault) missing(free int64) (int64, error) {
	space, err := v.measure(v.path)
	if err != nil {
		return 0, err
	}
	return free - space.Free, nil
}

func (v *Vault) checkRoom(size int64) error {
	missing, err := v.missing(size + v.reserve)
	if err != nil {
		return err
	}
	if missing > 0 {
		return &NoRoomError{Missing: missing}
	}
	return nil
}

func (v *Vault) makeRoom(ctx context.Context, free int64, now time.Time) error {
	for {
		missing, err := v.missing(free)
		if err != nil || missing <= 0 {
			return err
		}
		removed, err := v.removeOldest(ctx, now)
		if err != nil {
			return err
		}
		if !removed {
			return &NoRoomError{Missing: missing}
		}
	}
}

func (v *Vault) removeOldest(ctx context.Context, now time.Time) (bool, error) {
	kept, err := v.List(now)
	if err != nil {
		return false, err
	}
	surplus := surplusOf(kept, leastKept, "", now)
	if len(surplus) == 0 {
		return false, nil
	}
	if err := removeIfThere(v.folder, surplus[0].Name); err != nil {
		return false, err
	}
	return true, v.sweep(ctx, now)
}

func surplusOf(kept []Kept, count int, made string, now time.Time) []Kept {
	count = max(count, leastKept)
	var surplus []Kept
	updateSeen := false
	for _, candidate := range kept {
		isProtected := candidate.Name == made
		if candidate.Reason == BeforeUpdate && !updateSeen {
			updateSeen = true
			isProtected = isProtected || now.Sub(candidate.CreatedAt) < updateProtected
		}
		if count > 0 {
			count--
		} else if !isProtected {
			surplus = append(surplus, candidate)
		}
	}
	slices.Reverse(surplus)
	return surplus
}

func (v *Vault) Tidy(ctx context.Context, count int, made string, now time.Time) error {
	release, err := v.hold(ctx)
	if err != nil {
		return err
	}
	defer release()
	kept, err := v.List(now)
	if err != nil {
		return err
	}
	for _, old := range surplusOf(kept, count, made, now) {
		if err := removeIfThere(v.folder, old.Name); err != nil {
			return err
		}
	}
	return v.sweep(ctx, now)
}

func (v *Vault) Release(ctx context.Context, free int64, now time.Time) error {
	release, err := v.hold(ctx)
	if err != nil {
		return err
	}
	defer release()
	if err := v.makeRoom(ctx, free, now); err != nil && !errors.As(err, new(*NoRoomError)) {
		return err
	}
	return nil
}

func (v *Vault) Releasable(now time.Time) (int64, error) {
	kept, err := v.List(now)
	if err != nil {
		return 0, err
	}
	surplus := surplusOf(kept, leastKept, "", now)
	if len(surplus) == 0 {
		return 0, nil
	}
	var total int64
	staying := map[string]struct{}{}
	for _, candidate := range kept {
		if slices.Contains(surplus, candidate) {
			total += candidate.Size
			continue
		}
		contents, err := v.contentsOf(candidate.Name)
		if err != nil {
			return 0, err
		}
		for _, content := range contents {
			staying[content.SHA256] = struct{}{}
		}
	}
	err = v.eachContent(func(name string, information fs.FileInfo) error {
		if _, stays := staying[name]; !stays && !isShared(information) {
			total += information.Size()
		}
		return nil
	})
	return total, err
}

func (v *Vault) Size(now time.Time) (int64, error) {
	kept, err := v.List(now)
	if err != nil {
		return 0, err
	}
	var total int64
	for _, one := range kept {
		total += one.Size
	}
	err = v.eachContent(func(_ string, information fs.FileInfo) error {
		if !isShared(information) {
			total += information.Size()
		}
		return nil
	})
	return total, err
}

func (v *Vault) eachContent(visit func(name string, information fs.FileInfo) error) error {
	entries, err := fs.ReadDir(v.folder.FS(), contentsFolder)
	if err != nil {
		return fmt.Errorf("list the saved files: %w", err)
	}
	for _, entry := range entries {
		information, err := entry.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return fmt.Errorf("measure a saved file: %w", err)
		}
		if err := visit(entry.Name(), information); err != nil {
			return err
		}
	}
	return nil
}

func (v *Vault) sweep(ctx context.Context, now time.Time) error {
	kept, err := v.List(now)
	if err != nil {
		return err
	}
	if len(kept) == 0 {
		return nil
	}
	named := map[string]struct{}{}
	oldest := now
	for _, candidate := range kept {
		if err := ctx.Err(); err != nil {
			return err
		}
		contents, err := v.contentsOf(candidate.Name)
		if errors.Is(err, ErrDamaged) {
			return errors.Join(fmt.Errorf("read %s: %w", candidate.Name, err), v.setAside(candidate.Name))
		}
		if err != nil {
			return err
		}
		for _, content := range contents {
			named[content.SHA256] = struct{}{}
		}
		if at := candidate.orderAt(now); at.Before(oldest) {
			oldest = at
		}
	}
	if err := v.removeDamaged(oldest); err != nil {
		return err
	}
	return v.eachContent(func(name string, information fs.FileInfo) error {
		checksum, isDamaged := strings.CutSuffix(name, damagedSuffix)
		if _, isWanted := v.wanted[strings.TrimSuffix(name, partSuffix)]; isWanted {
			return nil
		}
		if _, isNamed := named[checksum]; isNamed || isDamaged && isShared(information) {
			return nil
		}
		return removeIfThere(v.folder, contentName(name))
	})
}

func (v *Vault) setAside(name string) error {
	if err := v.folder.Rename(name, name+damagedSuffix); err != nil {
		return fmt.Errorf("set a damaged backup aside: %w", err)
	}
	return nil
}

func (v *Vault) removeDamaged(before time.Time) error {
	return v.eachBackupFile(damagedSuffix, func(name string) error {
		described, isBackup := describeName(name)
		if isBackup && described.CreatedAt.Before(before) {
			return removeIfThere(v.folder, name+damagedSuffix)
		}
		return nil
	})
}

func (v *Vault) removePartsExcept(wanted string) error {
	return v.eachBackupFile(partSuffix, func(name string) error {
		if name+partSuffix == wanted {
			return nil
		}
		return removeIfThere(v.folder, name+partSuffix)
	})
}

func (v *Vault) eachBackupFile(suffix string, visit func(name string) error) error {
	entries, err := fs.ReadDir(v.folder.FS(), ".")
	if err != nil {
		return fmt.Errorf("list the backups: %w", err)
	}
	for _, entry := range entries {
		if name, found := strings.CutSuffix(entry.Name(), suffix); found && entry.Type().IsRegular() {
			if err := visit(name); err != nil {
				return err
			}
		}
	}
	return nil
}
