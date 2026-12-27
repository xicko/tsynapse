import type { ReactElement } from 'react';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { BottomSheet } from '../components/bottom-sheet';

const sheetId = 'combobox-sheet';

type Opened = { readonly title: string; readonly list: ReactElement };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'combobox-sheet': SheetDefinition<{ payload: Opened }>;
  }
}

export const openCombobox = (payload: Opened): void => void SheetManager.show(sheetId, { payload });

export const closeCombobox = (): Promise<unknown> => SheetManager.hide(sheetId);

export function ComboboxSheet({ payload }: SheetProps<'combobox-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''}>
      {payload?.list}
    </BottomSheet>
  );
}
