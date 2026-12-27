import type { Settings } from '@tsynapse/api';
import { Reveal, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

export function PicturesSwitch({ settings }: { readonly settings: Settings }) {
  const { unsaved, waits } = useSettings();
  const { mutate: save } = useChangeSettings();
  const { clipboardShared, clipboardPictures: shared } = settings;
  return (
    <Reveal open={clipboardShared === true && shared !== undefined}>
      <SwitchRow
        label="Pictures, too"
        hint={shared ? 'The last 5, each for an hour' : 'Nothing looks for a password in them'}
        value={shared}
        {...switchState(unsaved.clipboardPictures !== undefined, waits)}
        onChange={(clipboardPictures) => save({ clipboardPictures })}
      />
    </Reveal>
  );
}
