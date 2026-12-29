package skills

import (
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/xicko/tsynapse/server/internal/node/frontmatter"
)

var saysNo = []string{"", "~", "null", "false", "no", "off", "0"}

type frontMatter struct {
	Name      frontmatter.Line `yaml:"name"`
	About     frontmatter.Line `yaml:"description"`
	OwnerOnly answer           `yaml:"disable-model-invocation"`
	Hooks     presence         `yaml:"hooks"`
}

type answer bool

func (a *answer) UnmarshalYAML(value *yaml.Node) error {
	value = frontmatter.Meant(value)
	*a = answer(value.Kind != yaml.ScalarNode || !slices.Contains(saysNo, strings.ToLower(strings.TrimSpace(value.Value))))
	return nil
}

type presence bool

func (p *presence) UnmarshalYAML(value *yaml.Node) error {
	value = frontmatter.Meant(value)
	*p = presence(len(value.Content) > 0 || value.Kind == yaml.ScalarNode && value.Tag != "!!null")
	return nil
}
