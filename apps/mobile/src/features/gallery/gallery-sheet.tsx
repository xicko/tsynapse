import { BottomSheet, Card } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';

import type { MockData } from './mock-data';

const sheetId = 'gallery-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'gallery-sheet': SheetDefinition<{ payload: MockData }>;
  }
}

export function openGallerySheet(data: MockData): void {
  void SheetManager.show(sheetId, { payload: data });
}

export function GallerySheet({ payload }: SheetProps<'gallery-sheet'>) {
  if (!payload) return null;
  return (
    <BottomSheet id={sheetId} title={payload.line} subtitle={payload.address}>
      <SheetScroll>
        {payload.items.map(({ key, title, detail }) => (
          <Card key={key}>
            <Text>{title}</Text>
            <Text color="$textMuted">{detail}</Text>
          </Card>
        ))}
      </SheetScroll>
    </BottomSheet>
  );
}
