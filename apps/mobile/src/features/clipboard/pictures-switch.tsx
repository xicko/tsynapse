import type { Settings } from '@tsynapse/api';
import { Reveal, SwitchRow } from '@tsynapse/ui';

import { switchState } from '@/changes/switch-state';
import { useChangeSettings, useSettings } from '@/features/settings/settings-queries';

export function PicturesSwitch({ settings }: { readonly settings: Settings }) {
  const { unsaved, waits } = useSettings();
  const { mutate: save } = useChangeSettings();
  const { clipboardShared, clipboardPictures: shared, clipboardPicturesByThemselves } = settings;
  const isOffered = clipboardShared === true && shared !== undefined;
  return (
    <>
      <Reveal open={isOffered}>
        <SwitchRow
          label="Pictures, too"
          hint={shared ? 'The last 5, each for an hour' : 'Nothing looks for a password in them'}
          value={shared}
          {...switchState(unsaved.clipboardPictures !== undefined, waits)}
          onChange={(clipboardPictures) => save({ clipboardPictures })}
        />
      </Reveal>
      <Reveal open={isOffered && shared && clipboardPicturesByThemselves !== undefined}>
        <SwitchRow
          label="Pictures by themselves"
          hint="Computers send each screenshot, too"
          value={clipboardPicturesByThemselves}
          {...switchState(unsaved.clipboardPicturesByThemselves !== undefined, waits)}
          onChange={(byThemselves) => save({ clipboardPicturesByThemselves: byThemselves })}
        />
      </Reveal>
    </>
  );
}
