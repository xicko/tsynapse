package config

import (
	"os"
	"strings"
	"testing"

	"github.com/caarlos0/env/v11"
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
	for _, setting := range append(ofHub, ofNode...) {
		if name := prefix + strings.TrimPrefix(setting.Key, prefix); !strings.Contains(string(page), "`"+name) {
			t.Errorf("docs/settings.md does not name %s", name)
		}
	}
}
