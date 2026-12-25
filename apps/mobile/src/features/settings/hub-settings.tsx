import { Group, Reveal, StaleNotice, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useProblem } from '@/queries/use-problem';

import { LateNotifications } from './late-notifications';
import type { SettingsChange } from './settings-change';
import { useChangeSettings, useSettings } from './settings-queries';

export function HubSettings() {
  const { settings, unsaved, waits, error, refetch } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const problem = useProblem(error);

  return (
    <>
      <Reveal open={problem !== undefined} inGap="$5">
        <StaleNotice message={problem ?? ''} onRetry={() => void refetch()} />
      </Reveal>
      <Group>
        <SwitchRow
          label="Device alerts"
          hint="A message when a device comes or goes"
          value={settings?.alertsEnabled}
          {...switchState(unsaved.alertsEnabled !== undefined, waits)}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
        <SwitchRow
          label="Wake-on-LAN"
          hint="Lets this hub turn on sleeping computers"
          value={settings?.wakeEnabled}
          {...switchState(unsaved.wakeEnabled !== undefined, waits)}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
        {settings && settings.quietWhileInUse === undefined ? null : (
          <SwitchRow
            label="Quiet while a computer is in use"
            hint="What the computer shows reaches phones without a sound. Approvals always ring"
            value={settings?.quietWhileInUse}
            {...switchState(unsaved.quietWhileInUse !== undefined, waits)}
            onChange={(quietWhileInUse) => save({ quietWhileInUse })}
          />
        )}
      </Group>
      <LateNotifications
        settings={settings}
        unsaved={unsaved.sumUpNotifications !== undefined}
        waits={waits}
        onChange={(sumUpNotifications) => save({ sumUpNotifications })}
      />
    </>
  );
}
