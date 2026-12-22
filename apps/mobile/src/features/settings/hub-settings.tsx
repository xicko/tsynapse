import { Section, StaleNotice } from '@tsynapse/ui';

import { useProblem } from '@/queries/use-problem';

import { useChangeSettings, useSettings, type SettingsChange } from './settings-queries';
import { SwitchRow } from './switch-row';

export function HubSettings() {
  const { settings, unsaved, error, refetch } = useSettings();
  const { mutate } = useChangeSettings();
  const save = (change: SettingsChange) => mutate(change);
  const problem = useProblem(error);

  return (
    <>
      {problem ? <StaleNotice message={problem} onRetry={() => void refetch()} /> : null}
      <Section label="Alerts when devices come and go">
        <SwitchRow
          label="Device alerts"
          value={settings?.alertsEnabled}
          saving={unsaved.alertsEnabled !== undefined}
          onChange={(alertsEnabled) => save({ alertsEnabled })}
        />
      </Section>
      <Section label="Wake-on-LAN">
        <SwitchRow
          label="Wake-on-LAN"
          value={settings?.wakeEnabled}
          saving={unsaved.wakeEnabled !== undefined}
          onChange={(wakeEnabled) => save({ wakeEnabled })}
        />
      </Section>
    </>
  );
}
