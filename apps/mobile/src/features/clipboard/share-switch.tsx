import type { Settings } from '@tsynapse/api';
import { Group, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

export function ShareSwitch({ settings }: { readonly settings: Settings }) {
  const { unsaved, waits } = useSettings();
  const { mutate: save } = useChangeSettings();
  const { clipboardShared: shared } = settings;
  return (
    <Group>
      <SwitchRow
        label="Share what I copy"
        hint={
          shared ? 'Turning it off deletes what is not pinned' : 'Off. Nothing leaves this device'
        }
        value={shared}
        {...switchState(unsaved.clipboardShared !== undefined, waits)}
        onChange={(clipboardShared) => save({ clipboardShared })}
      />
    </Group>
  );
}
