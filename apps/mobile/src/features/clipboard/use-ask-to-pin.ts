import { t } from '@lingui/core/macro';
import type { Clip } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { isPinExplained, notePinExplained, pinNote } from './pin-note';
import { usePin } from './pin-queries';

export function useAskToPin() {
  const { mutate: pin } = usePin();
  return async (clip: Clip) => {
    if (!isPinExplained()) {
      const agreed = await confirm({
        title: t`Pin this text?`,
        message: pinNote,
        confirmLabel: t`Pin it`,
        icon: 'pin',
        because: 'access',
      });
      if (!agreed) return;
      notePinExplained();
    }
    pin(clip);
  };
}
