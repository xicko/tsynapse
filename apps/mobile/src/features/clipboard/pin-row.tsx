import { t } from '@lingui/core/macro';
import type { PinnedClip } from '@tsynapse/api';
import { Copy, PinOff } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { memo } from 'react';

import { previewOf } from './clip-text';
import { copyPin } from './copy-clip';
import { useUnpin } from './pin-queries';
import { actionsForText } from './text-actions';
import { TextRow } from './text-row';

type PinRowProps = { readonly pin: PinnedClip; readonly device: string };

export const PinRow = memo(function PinRow({ pin: { id, text }, device }: PinRowProps) {
  const unpin = useUnpin();
  const actions: readonly MenuItem[] = [
    { name: 'copy', label: t`Copy`, icon: Copy, run: () => void copyPin(text) },
    ...actionsForText(text),
    { name: 'unpin', label: t`Remove the pin`, icon: PinOff, danger: true, run: () => unpin(id) },
  ];
  const shown = previewOf(text);
  return (
    <TextRow
      title={t`Pinned text`}
      label={shown}
      shown={shown}
      facts={device}
      actions={actions}
      onPress={() => void copyPin(text)}
    />
  );
});
