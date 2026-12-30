package processes

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/shirou/gopsutil/v4/process"
)

const unnamed = "a program"

func Inside(ctx context.Context, folder string) (name string, err error) {
	ids, err := process.PidsWithContext(ctx)
	if err != nil {
		return "", fmt.Errorf("list the programs that run: %w", err)
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		running := process.Process{Pid: id}
		if int(id) != os.Getpid() && uses(ctx, &running, folder) {
			name, _ := running.NameWithContext(ctx)
			return cmp.Or(name, unnamed), nil
		}
	}
	return "", nil
}

func uses(ctx context.Context, running *process.Process, folder string) bool {
	for _, tell := range []func(context.Context) (string, error){running.CwdWithContext, running.ExeWithContext} {
		if place, err := tell(ctx); err == nil && isBelow(folder, place) {
			return true
		}
	}
	if words, err := running.CmdlineSliceWithContext(ctx); err == nil && slices.ContainsFunc(words, func(word string) bool { return mentions(word, folder) }) {
		return true
	}
	files, err := running.OpenFilesWithContext(ctx)
	return err == nil && slices.ContainsFunc(files, func(file process.OpenFilesStat) bool { return isBelow(folder, file.Path) })
}

func mentions(word, folder string) bool {
	for {
		_, after, isThere := strings.Cut(word, folder)
		if !isThere {
			return false
		}
		if after == "" || strings.ContainsAny(after[:1], `/\:;,"' `) {
			return true
		}
		word = after
	}
}

func isBelow(folder, place string) bool {
	return place == folder || strings.HasPrefix(place, folder+string(filepath.Separator))
}
