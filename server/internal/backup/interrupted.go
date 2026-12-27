package backup

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func ForgetInterrupted(ctx context.Context, place Place) error {
	staging := filepath.Join(place.FilesDir, stagingName)
	_, err := os.Lstat(staging)
	if place.FilesDir == "" || errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("look for the files of a restore: %w", err)
	}
	settings, err := connectionSettings(place.DatabaseURL)
	if err != nil {
		return err
	}
	left, err := connectTarget(ctx, settings, newSuffix)
	if err != nil {
		return err
	}
	defer left.close()
	for _, suffix := range []string{newSuffix, oldSuffix} {
		if _, err := left.maintenance.Exec(ctx, "DROP DATABASE IF EXISTS "+left.name(suffix)); err != nil {
			return fmt.Errorf("remove the database of a restore: %w", err)
		}
	}
	if err := os.RemoveAll(staging); err != nil {
		return fmt.Errorf("remove the files of a restore: %w", err)
	}
	return nil
}
