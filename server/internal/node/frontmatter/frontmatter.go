package frontmatter

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	fence        = "---"
	needsQuoting = "[{@`"
)

var (
	errNone    = errors.New("the file has no front matter")
	errNotText = errors.New("the field is not text")

	plainField = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*):[ \t]+([^\s'"|>].*)$`)
)

type Line string

func (l *Line) UnmarshalYAML(value *yaml.Node) error {
	value = Meant(value)
	if value.Kind != yaml.ScalarNode {
		return errNotText
	}
	if value.Tag != "!!null" {
		*l = Line(strings.Join(strings.Fields(value.Value), " "))
	}
	return nil
}

func Meant(value *yaml.Node) *yaml.Node {
	if value.Kind == yaml.AliasNode {
		return value.Alias
	}
	return value
}

func Read[T any](content []byte) (T, error) {
	var read, nothing T
	text, _, err := cut(content)
	if err != nil {
		return nothing, err
	}
	failure := yaml.Unmarshal([]byte(text), &read)
	if failure == nil {
		return read, nil
	}
	read = nothing
	if err := yaml.Unmarshal([]byte(quoted(text)), &read); err != nil {
		return nothing, fmt.Errorf("read the front matter: %w", failure)
	}
	return read, nil
}

func Rest(content []byte) string {
	_, rest, err := cut(content)
	if err != nil {
		return string(content)
	}
	return rest
}

func cut(content []byte) (inside, rest string, err error) {
	first, left, _ := strings.Cut(string(content), "\n")
	if strings.TrimSpace(first) != fence {
		return "", "", errNone
	}
	var lines []string
	for left != "" {
		var line string
		line, left, _ = strings.Cut(left, "\n")
		if strings.TrimSpace(line) == fence {
			return strings.Join(lines, "\n"), left, nil
		}
		lines = append(lines, strings.TrimSuffix(line, "\r"))
	}
	return "", "", errNone
}

func quoted(text string) string {
	lines := strings.Split(text, "\n")
	for index, written := range lines {
		field := plainField.FindStringSubmatch(written)
		if field != nil && needsQuotes(field[2]) {
			lines[index] = field[1] + ": '" + strings.ReplaceAll(strings.TrimSpace(field[2]), "'", "''") + "'"
		}
	}
	return strings.Join(lines, "\n")
}

func needsQuotes(value string) bool {
	return strings.Contains(value, ": ") || strings.HasSuffix(strings.TrimSpace(value), ":") || strings.ContainsAny(value[:1], needsQuoting)
}
