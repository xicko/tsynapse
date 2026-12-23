import { BottomSheet } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'note-text-sheet': SheetDefinition<{ payload: { readonly body: string } }>;
  }
}

export function NoteTextSheet({ payload }: SheetProps<'note-text-sheet'>) {
  return (
    <BottomSheet id="note-text-sheet" title="Select a part" subtitle="Hold the text to begin">
      <SheetScroll>
        <Text select="text" fontSize="$4">
          {payload?.body}
        </Text>
      </SheetScroll>
    </BottomSheet>
  );
}
