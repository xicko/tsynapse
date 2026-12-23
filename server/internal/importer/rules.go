package importer

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/xicko/tsynapse/server/internal/core"
	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const (
	oldTextRule    = "text"
	oldPackageRule = "packageIdentifier"
	textRule       = "text"
	appRule        = "app"
	longestPattern = 200
)

type ruleKey struct {
	kind     string
	pattern  string
	deviceID string
}

func (r *run) loadRules(ctx context.Context, queries *store.Queries) error {
	rows, err := queries.ListRules(ctx)
	if err != nil {
		return err
	}
	r.rules = map[ruleKey]bool{}
	for _, row := range rows {
		key := ruleKey{kind: row.Kind, pattern: row.Pattern}
		if row.DeviceID != nil {
			key.deviceID = *row.DeviceID
		}
		r.rules[key] = true
	}
	return nil
}

func (r *run) takeRule(ctx context.Context, item tsync.BlockRule) (verdict, error) {
	kind, pattern, problem := patternOf(item)
	if problem != "" {
		return skipped(problem), nil
	}
	wanted := store.ImportRuleParams{
		Kind: kindRules, SourceID: item.ID, RuleKind: kind, Pattern: pattern, CreatedAt: notAfter(item.CreatedAt, r.Now()),
	}
	key := ruleKey{kind: kind, pattern: strings.ToLower(pattern)}
	if item.DeviceID != "" {
		target, known := r.devices.current(item.DeviceID)
		if !known {
			return skipped(reasonNoDevice), nil
		}
		wanted.DeviceID, key.deviceID = &target, target
	}
	outcome := outcomeImported
	if r.rules[key] {
		outcome = outcomePresent
	}
	r.rules[key] = true
	if r.queries == nil {
		return verdict{outcome: outcome}, nil
	}
	wanted.ID = core.IDAt(wanted.CreatedAt)
	outcome, err := r.queries.ImportRule(ctx, wanted)
	return verdict{outcome: outcome}, err
}

func patternOf(item tsync.BlockRule) (kind, pattern, problem string) {
	switch item.Kind {
	case oldTextRule:
		kind, pattern = textRule, clean(item.Text)
	case oldPackageRule:
		kind, pattern = appRule, clean(item.Package)
	default:
		return "", "", "tsync has no such kind of rule"
	}
	if pattern == "" {
		return "", "", "the rule blocks nothing, because its text or app is empty"
	}
	if utf8.RuneCountInString(pattern) > longestPattern {
		return "", "", "the rule is longer than 200 characters. A shorter one would block more"
	}
	return kind, pattern, ""
}
