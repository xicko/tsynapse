import { t } from '@lingui/core/macro';
import { Group, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';
import { SavedDataNotes } from '@/queries/query-view';

import { AgentNotifications } from './agent-notifications';
import { Lookout } from './lookout';
import type { SettingsChange } from './settings-change';
import { useChangeSettings, useSettings } from './settings-queries';

export function HubSettings() {
  const { query, settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const stateOf = (field: keyof SettingsChange) =>
    query.isLoading ? { saving: true } : switchState(unsaved[field] !== undefined, waits);

  return (
    <>
      <SavedDataNotes query={query} inGap="$5" />
      <Group>
        <SwitchRow
          label={t`Devices come and go`}
          icon="devices"
          value={settings?.alertsEnabled}
          {...stateOf('alertsEnabled')}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
        <SwitchRow
          label={t`Wake on LAN`}
          icon="power"
          value={settings?.wakeEnabled}
          {...stateOf('wakeEnabled')}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
        {settings && settings.quietWhileInUse === undefined ? null : (
          <SwitchRow
            label={t`Quiet at a computer`}
            icon="quiet"
            value={settings?.quietWhileInUse}
            {...stateOf('quietWhileInUse')}
            onChange={(quietWhileInUse) => save({ quietWhileInUse })}
          />
        )}
        {settings && settings.ringsOnPhoneInUse === undefined ? null : (
          <SwitchRow
            label={t`Ring where I am`}
            icon="ring"
            onInfo={explains('ringing')}
            value={settings?.ringsOnPhoneInUse}
            {...stateOf('ringsOnPhoneInUse')}
            onChange={(ringsOnPhoneInUse) => save({ ringsOnPhoneInUse })}
          />
        )}
      </Group>
      <Lookout />
      <AgentNotifications settings={settings} unsaved={unsaved} waits={waits} onChange={save} />
    </>
  );
}
