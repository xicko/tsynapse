package git

import "context"

func (p Program) Files(ctx context.Context, folder string) ([]string, error) {
	output, err := p.read(ctx, call{folder: folder, arguments: []string{"ls-files", "-z", "--cached", "--others", "--exclude-standard"}})
	if err != nil {
		return nil, err
	}
	return records(output), nil
}
