import { BottomSheet, Text } from '@tsynapse/ui';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'note-text-sheet': SheetDefinition<{ payload: { readonly body: string } }>;
  }
}

export function NoteTextSheet({ payload }: SheetProps<'note-text-sheet'>) {
  return (
    <BottomSheet id="note-text-sheet" title="Select a part" subtitle="Hold the text to begin">
      <Text select="text" fontSize="$4">
        {payload?.body}
      </Text>
    </BottomSheet>
  );
}
