import type { Settings } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { explains } from '@/explained/explained-sheet';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

import { PicturesSwitch } from './pictures-switch';

export function ShareSwitch({ settings }: { readonly settings: Settings }) {
  const { unsaved, waits } = useSettings();
  const { mutate: save } = useChangeSettings();
  const { clipboardShared: shared } = settings;
  return (
    <Group>
      <SwitchRow
        label="Share clipboard"
        icon="clipboard"
        hint={shared ? 'Off deletes what is not pinned' : 'A password of plain words goes along'}
        onInfo={explains('copied')}
        value={shared}
        {...switchState(unsaved.clipboardShared !== undefined, waits)}
        onChange={(clipboardShared) => save({ clipboardShared })}
      />
      <PicturesSwitch settings={settings} />
    </Group>
  );
}
