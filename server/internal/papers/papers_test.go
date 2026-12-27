package papers

import (
	"strings"
	"testing"
)

func TestTheTitleComesFromTheContent(t *testing.T) {
	t.Parallel()
	for content, want := range map[string]string{
		"# The plan\n\ntext":                       "The plan",
		"\ntext first\n\n## Later ##\n":            "Later",
		"```sh\n# a comment\n```\n# The plan":      "The plan",
		"#hashtag\n#\n####### seven\n# The plan\n": "The plan",
		"only text": "",
	} {
		if title := Title(strings.NewReader(content), true); title != want {
			t.Errorf("%q has the title %q, want %q", content, title, want)
		}
	}
	if title := Title(strings.NewReader("<title>The plan</title><h1>Other</h1>"), false); title != "The plan" {
		t.Errorf("the page has the title %q", title)
	}
}
