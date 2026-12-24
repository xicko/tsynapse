package git

import (
	"context"
	"fmt"
	"path"
	"slices"
	"strings"
)

var (
	handmadeNames     = []string{".env*", "*.local", "*.pem", "*.key"}
	dependencyFolders = []string{"node_modules", "vendor", "venv", ".venv", "site-packages", "pods"}
)

func isHandmade(file string) bool {
	folders := strings.Split(strings.ToLower(file), "/")
	name := folders[len(folders)-1]
	isDependency := slices.ContainsFunc(folders[:len(folders)-1], func(folder string) bool { return slices.Contains(dependencyFolders, folder) })
	return !isDependency && slices.ContainsFunc(handmadeNames, func(pattern string) bool {
		fits, _ := path.Match(pattern, name)
		return fits
	})
}

func (p private) handmade(ctx context.Context) ([]string, error) {
	arguments := []string{"ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--"}
	for _, pattern := range handmadeNames {
		arguments = append(arguments, ":(glob,icase)**/"+pattern)
	}
	output, err := p.runWith(ctx, []string{"GIT_LITERAL_PATHSPECS=0"}, nil, arguments...)
	if err != nil {
		return nil, fmt.Errorf("look for ignored files: %w", err)
	}
	found := slices.DeleteFunc(records(output), func(file string) bool { return !isHandmade(file) })
	slices.Sort(found)
	return found, nil
}
