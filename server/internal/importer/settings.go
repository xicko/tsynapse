package importer

import (
	"context"
	"slices"

	"github.com/xicko/tsynapse/server/internal/importer/store"
	"github.com/xicko/tsynapse/server/internal/importer/tsync"
)

const settingsID = "global_settings"

func (o old) muted() []string {
	ids := []string{}
	for _, settings := range o.settings {
		if settings.ID != settingsID {
			continue
		}
		for _, id := range settings.MutedDevices {
			if !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

func (o old) hasSettings() bool {
	return slices.ContainsFunc(o.settings, func(item tsync.OldSettings) bool { return item.ID == settingsID })
}

func (r *run) takeSettings(ctx context.Context, item tsync.OldSettings) (verdict, error) {
	if item.ID != settingsID {
		return skipped("tsync itself does not use this document"), nil
	}
	alerts := item.AlertsEnabled != nil && *item.AlertsEnabled
	wake := item.WakeEnabled == nil || *item.WakeEnabled
	turnsOffAlerts, turnsOffWake := r.settings.AlertsEnabled && !alerts, r.settings.WakeEnabled && !wake
	decision := verdict{outcome: outcomePresent}
	if turnsOffAlerts || turnsOffWake {
		decision.outcome = outcomeImported
	}
	if turnsOffAlerts {
		decision.notes = append(decision.notes, "alerts are off in tsync, so they are off in tsynapse too. Switch them on in the settings of tsynapse if you want them")
	}
	if turnsOffWake {
		decision.notes = append(decision.notes, "waking computers is switched off in tsync, so it is off in tsynapse too")
	}
	if r.queries == nil {
		return decision, nil
	}
	outcome, err := r.queries.ImportSettings(ctx, store.ImportSettingsParams{
		Kind: kindSettings, SourceID: item.ID, AlertsEnabled: alerts, WakeEnabled: wake,
	})
	decision.outcome = outcome
	return decision, err
}
