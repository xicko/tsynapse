import {
  BottomSheet,
  Button,
  Card,
  SheetButton,
  SheetButtons,
  Text,
  TextField,
} from '@tsynapse/ui';
import { openCombobox } from '@tsynapse/ui/fields/combobox-sheet';
import { SelectField } from '@tsynapse/ui/fields/select-field';
import { type SheetDefinition, SheetManager, type SheetProps } from '@tsynapse/ui/sheets';
import { useState } from 'react';

import { openSheet } from '@/sheets/open-sheet';

import type { MockData } from './mock-data';

const sheetId = 'gallery-sheet';

type GallerySheetPayload = { readonly data: MockData; readonly isForm: boolean };

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'gallery-sheet': SheetDefinition<{ payload: GallerySheetPayload }>;
  }
}

export function openGallerySheet(data: MockData, isForm = false): void {
  void openSheet(sheetId, { data, isForm });
}

function MenuInside({ labels }: Pick<MockData, 'labels'>) {
  const [chosen, setChosen] = useState('0');
  const offers = labels.map((label, index) => ({ value: String(index), label }));
  return <SelectField label="A menu" value={chosen} offers={offers} onChange={setChosen} />;
}

const openAbove = ({ line, labels }: MockData) =>
  openCombobox({ title: line, list: <MenuInside labels={labels} /> });

function Fields({ labels, line }: MockData) {
  const [typed, setTyped] = useState<Readonly<Record<number, string>>>({});
  return (
    <>
      {labels.map((label, index) => (
        <TextField
          key={label}
          label={label}
          placeholder={line}
          value={typed[index] ?? ''}
          onChangeText={(text) => setTyped({ ...typed, [index]: text })}
        />
      ))}
      <SheetButtons>
        <SheetButton icon="agree" onPress={() => void SheetManager.hide(sheetId)}>
          Done
        </SheetButton>
      </SheetButtons>
    </>
  );
}

function Things(data: MockData) {
  return (
    <>
      <MenuInside labels={data.labels} />
      <Button self="flex-start" onPress={() => openAbove(data)}>
        Open a sheet above it
      </Button>
      {data.items.map(({ key, title, detail }) => (
        <Card key={key}>
          <Text>{title}</Text>
          <Text color="$textMuted">{detail}</Text>
        </Card>
      ))}
    </>
  );
}

export function GallerySheet({ payload }: SheetProps<'gallery-sheet'>) {
  if (!payload) return null;
  const { data, isForm } = payload;
  return (
    <BottomSheet id={sheetId} title={data.line} subtitle={data.address} fillsPhone={isForm}>
      {isForm ? <Fields {...data} /> : <Things {...data} />}
    </BottomSheet>
  );
}
