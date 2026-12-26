import type { Clip } from '@tsynapse/api';
import { Copy, ExternalLink, Eye, EyeOff, Share2, TextSelect, Trash2 } from '@tamagui/lucide-icons';
import { RowButton, type MenuItem } from '@tsynapse/ui';
import { memo, useState } from 'react';
import { Platform, Share } from 'react-native';
import { SheetManager } from 'react-native-actions-sheet';
import { Text, View, YStack } from 'tamagui';

import { linksOf } from '@/features/notes/note-parts';
import { openAddress } from '@/features/notes/open-address';

import { useDeleteClip } from './clip-queries';
import { factsOf, hiddenText, previewOf } from './clip-text';
import { copyClip } from './copy-clip';

type ClipRowProps = {
  readonly clip: Clip;
  readonly device: string;
  readonly now: number;
};

function forWhoCanSeeIt({ text }: Clip): readonly MenuItem[] {
  const [link] = linksOf(text);
  const open: MenuItem[] = link
    ? [
        {
          name: 'open',
          label: 'Open the link',
          icon: ExternalLink,
          run: () => void openAddress(link),
        },
      ]
    : [];
  if (Platform.OS === 'web') return open;
  return [
    ...open,
    {
      name: 'select',
      label: 'Select a part',
      icon: TextSelect,
      run: () => void SheetManager.show('note-text-sheet', { payload: { body: text } }),
    },
    {
      name: 'share',
      label: 'Share',
      icon: Share2,
      run: () => void Share.share({ message: text }),
    },
  ];
}

export const ClipRow = memo(function ClipRow({ clip, device, now }: ClipRowProps) {
  const { id, text, sensitive } = clip;
  const { mutate: remove } = useDeleteClip();
  const [open, setOpen] = useState(false);
  const hidden = sensitive === true && !open;
  const shown = hidden ? hiddenText : previewOf(text);
  const facts = factsOf(clip, device, now);
  const reveal: MenuItem = {
    name: 'reveal',
    label: open ? 'Hide' : 'Show',
    icon: open ? EyeOff : Eye,
    run: () => setOpen(!open),
  };
  const menu: readonly MenuItem[] = [
    { name: 'copy', label: 'Copy', icon: Copy, run: () => void copyClip(clip) },
    ...(sensitive ? [reveal] : forWhoCanSeeIt(clip)),
    { name: 'delete', label: 'Delete', icon: Trash2, danger: true, run: () => remove(id) },
  ];
  return (
    <RowButton
      title={hidden ? 'Hidden text' : 'Copied text'}
      label={`${hidden ? 'Hidden text' : shown}, ${facts}`}
      actions={menu}
      onPress={() => void copyClip(clip)}
    >
      <YStack flex={1} minW={0} gap="$1">
        <Text text="left" fontSize="$3" numberOfLines={3}>
          {shown}
        </Text>
        <Text text="left" fontSize="$2" color="$textMuted" numberOfLines={1}>
          {facts}
        </Text>
      </YStack>
      <View shrink={0} self="center">
        <Copy size={18} color="$textFaint" />
      </View>
    </RowButton>
  );
});
