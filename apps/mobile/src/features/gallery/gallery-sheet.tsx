import { BottomSheet, Button, Card, Text } from '@tsynapse/ui';
import { openCombobox } from '@tsynapse/ui/fields/combobox-sheet';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { openSheet } from '@/sheets/open-sheet';

import type { MockData } from './mock-data';

const sheetId = 'gallery-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'gallery-sheet': SheetDefinition<{ payload: MockData }>;
  }
}

export function openGallerySheet(data: MockData): void {
  void openSheet(sheetId, data);
}

function MenuInside({ labels }: Pick<MockData, 'labels'>) {
  const [chosen, setChosen] = useState('0');
  const offers = labels.map((label, index) => ({ value: String(index), label }));
  return <SelectField label="A menu" value={chosen} offers={offers} onChange={setChosen} />;
}

const openAbove = ({ line, labels }: MockData) =>
  openCombobox({ title: line, list: <MenuInside labels={labels} /> });

export function GallerySheet({ payload }: SheetProps<'gallery-sheet'>) {
  if (!payload) return null;
  return (
    <BottomSheet id={sheetId} title={payload.line} subtitle={payload.address}>
      <MenuInside labels={payload.labels} />
      <Button self="flex-start" onPress={() => openAbove(payload)}>
        Open a sheet above it
      </Button>
      {payload.items.map(({ key, title, detail }) => (
        <Card key={key}>
          <Text>{title}</Text>
          <Text color="$textMuted">{detail}</Text>
        </Card>
      ))}
    </BottomSheet>
  );
}
