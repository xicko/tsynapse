package skills

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	fence        = "---"
	needsQuoting = "[{@`"
)

var (
	errNoFrontMatter = errors.New("the file has no front matter")
	errNotText       = errors.New("the field is not text")

	plainField = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_-]*):[ \t]+([^\s'"|>].*)$`)
	saysNo     = []string{"", "~", "null", "false", "no", "off", "0"}
)

type frontMatter struct {
	Name      line     `yaml:"name"`
	About     line     `yaml:"description"`
	OwnerOnly answer   `yaml:"disable-model-invocation"`
	Hooks     presence `yaml:"hooks"`
}

type line string

func (l *line) UnmarshalYAML(value *yaml.Node) error {
	value = meant(value)
	if value.Kind != yaml.ScalarNode {
		return errNotText
	}
	if value.Tag != "!!null" {
		*l = line(strings.Join(strings.Fields(value.Value), " "))
	}
	return nil
}

type answer bool

func (a *answer) UnmarshalYAML(value *yaml.Node) error {
	value = meant(value)
	*a = answer(value.Kind != yaml.ScalarNode || !slices.Contains(saysNo, strings.ToLower(strings.TrimSpace(value.Value))))
	return nil
}

type presence bool

func (p *presence) UnmarshalYAML(value *yaml.Node) error {
	value = meant(value)
	*p = presence(len(value.Content) > 0 || value.Kind == yaml.ScalarNode && value.Tag != "!!null")
	return nil
}

func meant(value *yaml.Node) *yaml.Node {
	if value.Kind == yaml.AliasNode {
		return value.Alias
	}
	return value
}

func readFrontMatter(content []byte) (frontMatter, error) {
	text, err := cutFrontMatter(content)
	if err != nil {
		return frontMatter{}, err
	}
	var read frontMatter
	failure := yaml.Unmarshal([]byte(text), &read)
	if failure == nil {
		return read, nil
	}
	read = frontMatter{}
	if err := yaml.Unmarshal([]byte(quoted(text)), &read); err != nil {
		return frontMatter{}, fmt.Errorf("read the front matter: %w", failure)
	}
	return read, nil
}

func cutFrontMatter(content []byte) (string, error) {
	lines := bufio.NewScanner(bytes.NewReader(content))
	lines.Buffer(nil, len(content)+1)
	if !lines.Scan() || strings.TrimSpace(lines.Text()) != fence {
		return "", errNoFrontMatter
	}
	var inside []string
	for lines.Scan() {
		if strings.TrimSpace(lines.Text()) == fence {
			return strings.Join(inside, "\n"), nil
		}
		inside = append(inside, lines.Text())
	}
	return "", errNoFrontMatter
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
