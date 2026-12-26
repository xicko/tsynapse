import { Copy, ExternalLink, Share2, TextSelect } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';
import { SheetManager } from '@tsynapse/ui/sheets';
import { Platform, Share } from 'react-native';

import { copyText } from '@/components/copy-text';
import { usePageEntries } from '@/features/pages/use-page-entries';
import { openSheet } from '@/sheets/open-sheet';

import { linksOf } from './note-parts';
import { openAddress } from './open-address';

const mostLinks = 3;

export const copyNote = (body: string): void => void copyText(body, 'Note');

function onlyOnPhones(body: string): readonly MenuItem[] {
  if (Platform.OS === 'web') return [];
  return [
    {
      name: 'select',
      label: 'Select a part',
      icon: TextSelect,
      run: () => void openSheet('note-text-sheet', { body }),
    },
    {
      name: 'share',
      label: 'Share',
      icon: Share2,
      run: () => void Share.share({ message: body }),
    },
  ];
}

export function useNoteMenu(body: string, others: readonly MenuItem[]): readonly MenuItem[] {
  const links = linksOf(body).slice(0, mostLinks);
  const elsewhere = usePageEntries(links);
  return [
    ...links.map((link) => ({
      name: `open ${link}`,
      label: links.length > 1 ? `Open ${new URL(link).host}` : 'Open the link',
      icon: ExternalLink,
      run: () => void openAddress(link),
    })),
    ...elsewhere,
    { name: 'copy', label: 'Copy', icon: Copy, run: () => copyNote(body) },
    ...onlyOnPhones(body),
    ...others,
  ];
}
