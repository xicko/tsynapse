import { t } from '@lingui/core/macro';
import { SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';
import { useTellMissing } from '@/queries/missing-parts';

export function WakeSwitch() {
  const { query, settings, unsaved, waits } = useSettings();
  useTellMissing(query, t`the settings`);
  const { mutate } = useChangeSettings();
  const state = query.isLoading
    ? { saving: true }
    : switchState(unsaved.wakeEnabled !== undefined, waits);
  return (
    <SwitchRow
      label={t`Wake on LAN`}
      icon="power"
      value={settings?.wakeEnabled}
      {...state}
      onChange={(wakeEnabled) => mutate({ wakeEnabled })}
    />
  );
}
