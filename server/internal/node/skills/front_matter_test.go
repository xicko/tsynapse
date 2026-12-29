package skills

import (
	"strings"
	"testing"

	"github.com/xicko/tsynapse/server/internal/node/frontmatter"
)

func TestTheFrontMatterOfASkill(t *testing.T) {
	t.Parallel()
	for name, example := range map[string]struct {
		written string
		want    frontMatter
	}{
		"plain":               {"name: tidy\ndescription: Tidies up", frontMatter{Name: "tidy", About: "Tidies up"}},
		"a folded text":       {"description: >\n  Tidies\n  up\n\n  well", frontMatter{About: "Tidies up well"}},
		"a colon in the text": {"name: tidy\ndescription: Tidy for AWS: it's quick", frontMatter{Name: "tidy", About: "Tidy for AWS: it's quick"}},
		"a bracket first":     {"description: [beta] Tidies up", frontMatter{About: "[beta] Tidies up"}},
		"a number as a name":  {"name: 42\ndescription: Counts", frontMatter{Name: "42", About: "Counts"}},
		"nothing said":        {"name: tidy\ndescription:", frontMatter{Name: "tidy"}},
		"other fields":        {"description: Tidies\nmetadata:\n  description: Other\nallowed-tools: [Bash]", frontMatter{About: "Tidies"}},
		"an alias":            {"title: &a Tidies\ndescription: *a", frontMatter{About: "Tidies"}},
		"only for the owner":  {"description: a\ndisable-model-invocation: true", frontMatter{About: "a", OwnerOnly: true}},
		"yes in a string":     {"description: a\ndisable-model-invocation: \"Yes\"", frontMatter{About: "a", OwnerOnly: true}},
		"an odd answer":       {"description: a\ndisable-model-invocation: [1]", frontMatter{About: "a", OwnerOnly: true}},
		"not only the owner":  {"description: a\ndisable-model-invocation: false", frontMatter{About: "a"}},
		"no answer":           {"description: a\ndisable-model-invocation:", frontMatter{About: "a"}},
		"hooks":               {"description: a\nhooks:\n  Stop:\n    - hooks: []", frontMatter{About: "a", Hooks: true}},
		"empty hooks":         {"description: a\nhooks: {}", frontMatter{About: "a"}},
	} {
		read, err := frontmatter.Read[frontMatter]([]byte("---\n" + example.written + "\n---\n\nname: other\n"))
		if err != nil || read != example.want {
			t.Errorf("%s: %+v, %v", name, read, err)
		}
	}
	if read, err := frontmatter.Read[frontMatter]([]byte("---\r\nname: tidy\r\ndescription: a\r\n---\r\n")); err != nil || read.Name != "tidy" {
		t.Errorf("with the line ends of Windows: %+v, %v", read, err)
	}
}

func TestAFrontMatterThatCannotBeRead(t *testing.T) {
	t.Parallel()
	bomb := "a: &a [x, x, x, x, x, x, x, x, x, x]\n"
	for _, letter := range []string{"b", "c", "d", "e", "f", "g", "h", "i"} {
		before := string(letter[0] - 1)
		bomb += letter + ": &" + letter + " [" + strings.TrimSuffix(strings.Repeat("*"+before+", ", 10), ", ") + "]\n"
	}
	for name, content := range map[string]string{
		"nothing":            "",
		"no front matter":    "# Tidy\n",
		"no end":             "---\nname: tidy\ndescription: a\n",
		"a list as the text": "---\ndescription: \n  - a\n---\n",
		"broken":             "---\ndescription: \"a\n---\n",
		"a bomb":             "---\n" + bomb + "description: *i\n---\n",
	} {
		if read, err := frontmatter.Read[frontMatter]([]byte(content)); err == nil {
			t.Errorf("%s was read as %+v", name, read)
		}
	}
}
