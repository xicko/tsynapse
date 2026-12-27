package processes

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/shirou/gopsutil/v4/process"
)

func AnyInside(ctx context.Context, folder string) (bool, error) {
	ids, err := process.PidsWithContext(ctx)
	if err != nil {
		return false, fmt.Errorf("list the programs that run: %w", err)
	}
	for _, id := range ids {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		running := process.Process{Pid: id}
		for _, tell := range []func(context.Context) (string, error){running.CwdWithContext, running.ExeWithContext} {
			if place, err := tell(ctx); err == nil && isBelow(folder, place) {
				return true, nil
			}
		}
	}
	return false, nil
}

func isBelow(folder, place string) bool {
	return place == folder || strings.HasPrefix(place, folder+string(filepath.Separator))
}
