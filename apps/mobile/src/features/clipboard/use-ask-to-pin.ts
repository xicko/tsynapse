import type { Clip } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { isPinExplained, notePinExplained, pinNote } from './pin-note';
import { usePin } from './pin-queries';

export function useAskToPin() {
  const { mutate: pin } = usePin();
  return async (clip: Clip) => {
    if (!isPinExplained()) {
      const agreed = await confirm({
        title: 'Pin this text?',
        message: pinNote,
        confirmLabel: 'Pin it',
      });
      if (!agreed) return;
      notePinExplained();
    }
    pin(clip);
  };
}
