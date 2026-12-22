package config

import (
	"fmt"
	"strings"
)

type AppAliases map[string]string

func (a *AppAliases) UnmarshalText(text []byte) error {
	aliases, err := parseAppAliases(string(text))
	if err != nil {
		return fmt.Errorf("TSYN_APP_ALIASES: %w", err)
	}
	*a = aliases
	return nil
}

func parseAppAliases(list string) (AppAliases, error) {
	aliases, spellings := AppAliases{}, map[string]string{}
	for pair := range strings.SplitSeq(list, ",") {
		alias, app, _ := strings.Cut(pair, ":")
		alias, app = strings.ToLower(strings.TrimSpace(alias)), strings.TrimSpace(app)
		if alias == "" || app == "" || strings.Contains(app, ":") {
			return nil, fmt.Errorf("%q is not an alias:app pair", pair)
		}
		key := strings.ToLower(app)
		if alias == key {
			return nil, fmt.Errorf("%q is an alias of itself", app)
		}
		if _, known := spellings[key]; !known {
			spellings[key] = app
		}
		if other, known := aliases[alias]; known && other != spellings[key] {
			return nil, fmt.Errorf("%q is an alias of both %q and %q", alias, other, app)
		}
		aliases[alias] = spellings[key]
	}
	for key, app := range spellings {
		if target, chained := aliases[key]; chained {
			return nil, fmt.Errorf("%q is used as an app, but it is itself an alias of %q", app, target)
		}
	}
	return aliases, nil
}
