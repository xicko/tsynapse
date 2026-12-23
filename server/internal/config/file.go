package config

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

const (
	largestFile = 1 << 20
	privateMode = 0o600
	othersMay   = 0o077
)

func ReadFile(path string) (map[string]string, error) {
	file, err := os.OpenInRoot(filepath.Dir(path), filepath.Base(path))
	if err != nil {
		return nil, fmt.Errorf("open the settings: %w", err)
	}
	defer func() { _ = file.Close() }()
	information, err := file.Stat()
	if err != nil {
		return nil, fmt.Errorf("look at the settings: %w", err)
	}
	if runtime.GOOS != "windows" && information.Mode().Perm()&othersMay != 0 {
		return nil, fmt.Errorf("other accounts can read %s, run: chmod 600 %q", path, path)
	}
	content, err := io.ReadAll(io.LimitReader(file, largestFile))
	if err != nil {
		return nil, fmt.Errorf("read the settings: %w", err)
	}
	values, err := parseLines(string(content))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return values, nil
}

func parseLines(content string) (map[string]string, error) {
	values := map[string]string{}
	number := 0
	for line := range strings.Lines(content) {
		number++
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, value, assigned := strings.Cut(line, "=")
		name = strings.TrimSpace(name)
		if !assigned || !strings.HasPrefix(name, prefix) {
			return nil, fmt.Errorf("line %d is not a setting such as TSYN_LOG_LEVEL=info", number)
		}
		if _, repeated := values[name]; repeated {
			return nil, fmt.Errorf("line %d sets %s a second time", number, name)
		}
		values[name] = strings.TrimSpace(value)
	}
	return values, nil
}

func WriteFile(path string, values map[string]string) error {
	var content strings.Builder
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if strings.ContainsAny(values[name], "\r\n") {
			return fmt.Errorf("%s must be one line", name)
		}
		fmt.Fprintf(&content, "%s=%s\n", name, values[name])
	}
	unfinished := path + ".new"
	if err := os.Remove(unfinished); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove an unfinished settings file: %w", err)
	}
	if err := os.WriteFile(unfinished, []byte(content.String()), privateMode); err != nil {
		return fmt.Errorf("write the settings: %w", err)
	}
	if err := os.Rename(unfinished, path); err != nil {
		return fmt.Errorf("replace the settings: %w", err)
	}
	return nil
}
