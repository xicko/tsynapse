package config

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/caarlos0/env/v11"
)

var (
	rowOfSetting = regexp.MustCompile("(?m)^\\| (`TSYN_.*) \\|$")
	nameInRow    = regexp.MustCompile("`(TSYN_[A-Z_]+)`")
	valueInRow   = regexp.MustCompile("^`([^`]*)`")
)

func TestEverySettingIsDescribed(t *testing.T) {
	t.Parallel()
	page, err := os.ReadFile("../../../docs/settings.md")
	if err != nil {
		t.Fatal(err)
	}
	ofHub, err := env.GetFieldParamsWithOptions(&Hub{}, env.Options{Prefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	ofNode, err := env.GetFieldParamsWithOptions(&Node{}, env.Options{Prefix: prefix})
	if err != nil {
		t.Fatal(err)
	}
	if len(ofHub) < 20 || len(ofNode) < 20 {
		t.Fatalf("found only %d settings of the hub and %d of a node", len(ofHub), len(ofNode))
	}
	ofBoth := slices.Concat(ofHub, ofNode)
	for _, setting := range ofBoth {
		if !strings.Contains(string(page), "`"+setting.Key) {
			t.Errorf("docs/settings.md does not name %s", setting.Key)
		}
	}
	rows := rowOfSetting.FindAllStringSubmatch(string(page), -1)
	if len(rows) < 30 {
		t.Fatalf("found only %d rows in docs/settings.md", len(rows))
	}
	for _, row := range rows {
		cells := strings.Split(row[1], " | ")
		shown := valueInRow.FindStringSubmatch(cells[len(cells)-1])
		for _, name := range nameInRow.FindAllStringSubmatch(cells[0], -1) {
			at := slices.IndexFunc(ofBoth, func(setting env.FieldParams) bool { return setting.Key == name[1] })
			switch {
			case at < 0:
				t.Errorf("docs/settings.md names %s, and nothing reads it", name[1])
			case name[1] == "TSYN_NODE_CAPABILITIES":
			case shown != nil && ofBoth[at].HasDefaultValue && shown[1] != ofBoth[at].DefaultValue:
				t.Errorf("docs/settings.md says that %s is %q, and it is %q", name[1], shown[1], ofBoth[at].DefaultValue)
			}
		}
	}
}
