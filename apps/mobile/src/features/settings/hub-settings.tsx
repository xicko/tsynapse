import { Group, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { SavedDataNotes } from '@/queries/query-view';

import { AgentNotifications } from './agent-notifications';
import type { SettingsChange } from './settings-change';
import { useChangeSettings, useSettings } from './settings-queries';

export function HubSettings() {
  const { query, settings, unsaved, waits } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);

  return (
    <>
      <SavedDataNotes query={query} inGap="$5" />
      <Group>
        <SwitchRow
          label="Tell me when devices come or go"
          value={settings?.alertsEnabled}
          {...switchState(unsaved.alertsEnabled !== undefined, waits)}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
        <SwitchRow
          label="Wake-on-LAN"
          value={settings?.wakeEnabled}
          {...switchState(unsaved.wakeEnabled !== undefined, waits)}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
        {settings && settings.quietWhileInUse === undefined ? null : (
          <SwitchRow
            label="Quiet while a computer is in use"
            value={settings?.quietWhileInUse}
            {...switchState(unsaved.quietWhileInUse !== undefined, waits)}
            onChange={(quietWhileInUse) => save({ quietWhileInUse })}
          />
        )}
        {settings && settings.ringsOnPhoneInUse === undefined ? null : (
          <SwitchRow
            label="Ring only on the phone in use"
            hint="The others show it without a sound. Urgent messages ring everywhere. Each phone has to allow it on its own page"
            value={settings?.ringsOnPhoneInUse}
            {...switchState(unsaved.ringsOnPhoneInUse !== undefined, waits)}
            onChange={(ringsOnPhoneInUse) => save({ ringsOnPhoneInUse })}
          />
        )}
      </Group>
      <AgentNotifications settings={settings} unsaved={unsaved} waits={waits} onChange={save} />
    </>
  );
}
