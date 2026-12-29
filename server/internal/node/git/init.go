package git

import (
	"context"
	"fmt"
)

func (p Program) Init(ctx context.Context, folder string) error {
	if _, err := p.read(ctx, call{folder: folder, arguments: []string{"init", "--quiet"}}); err != nil {
		return fmt.Errorf("make a repository: %w", err)
	}
	return nil
}
