import type { Clip } from '@tsynapse/api';
import { Copy, Eye, EyeOff, Pin, Trash2 } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { memo, useState } from 'react';

import { useDeleteClip } from './clip-queries';
import { factsOf, hiddenText, previewOf } from './clip-text';
import { copyClip } from './copy-clip';
import { actionsForText } from './text-actions';
import { TextRow } from './text-row';
import { useAskToPin } from './use-ask-to-pin';

type ClipRowProps = {
  readonly clip: Clip;
  readonly device: string;
  readonly now: number;
  readonly canPin: boolean;
};

export const ClipRow = memo(function ClipRow({ clip, device, now, canPin }: ClipRowProps) {
  const { id, text, sensitive } = clip;
  const { mutate: remove } = useDeleteClip();
  const askToPin = useAskToPin();
  const [open, setOpen] = useState(false);
  const hidden = sensitive === true && !open;
  const shown = hidden ? hiddenText : previewOf(text);
  const reveal: MenuItem = {
    name: 'reveal',
    label: open ? 'Hide' : 'Show',
    icon: open ? EyeOff : Eye,
    run: () => setOpen(!open),
  };
  const pin: MenuItem = { name: 'pin', label: 'Pin', icon: Pin, run: () => void askToPin(clip) };
  const actions: readonly MenuItem[] = [
    { name: 'copy', label: 'Copy', icon: Copy, run: () => void copyClip(clip) },
    ...(sensitive ? [reveal] : [...(canPin ? [pin] : []), ...actionsForText(text)]),
    { name: 'delete', label: 'Delete', icon: Trash2, danger: true, run: () => remove(id) },
  ];
  return (
    <TextRow
      title={hidden ? 'Hidden text' : 'Copied text'}
      label={hidden ? 'Hidden text' : shown}
      shown={shown}
      facts={factsOf(clip, device, now)}
      actions={actions}
      onPress={() => void copyClip(clip)}
    />
  );
});
