import { t } from '@lingui/core/macro';
import type { Settings } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

import { PicturesSwitch } from './pictures-switch';
import { TrustedAppsRow } from './trusted-apps-row';

export function ShareSwitch({ settings }: { readonly settings: Settings }) {
  const { unsaved, waits } = useSettings();
  const { mutate: save } = useChangeSettings();
  const { clipboardShared: shared } = settings;
  return (
    <Group>
      <SwitchRow
        label={t`Share clipboard`}
        icon="clipboard"
        hint={
          shared ? t`Off deletes what is not pinned` : t`A password of plain words is sent, too`
        }
        onInfo={explains('copied')}
        value={shared}
        {...switchState(unsaved.clipboardShared !== undefined, waits)}
        onChange={(clipboardShared) => save({ clipboardShared })}
      />
      <PicturesSwitch settings={settings} />
      <TrustedAppsRow />
    </Group>
  );
}
