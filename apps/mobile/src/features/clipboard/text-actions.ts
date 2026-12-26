import { ExternalLink, Share2, TextSelect } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';
import { Platform, Share } from 'react-native';

import { linksOf } from '@/features/notes/note-parts';
import { openAddress } from '@/features/notes/open-address';
import { openSheet } from '@/sheets/open-sheet';

export function actionsForText(text: string): readonly MenuItem[] {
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
      run: () => void openSheet('note-text-sheet', { body: text }),
    },
    {
      name: 'share',
      label: 'Share',
      icon: Share2,
      run: () => void Share.share({ message: text }),
    },
  ];
}
