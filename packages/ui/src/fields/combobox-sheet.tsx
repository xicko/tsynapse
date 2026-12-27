import type { ReactElement } from 'react';

import { BottomSheet } from '../components/bottom-sheet';
import { SheetManager, type SheetDefinition, type SheetProps } from '../sheets';

const sheetId = 'combobox-sheet';

type Opened = { readonly title: string; readonly list: ReactElement };

declare module '../sheets' {
  interface Sheets {
    'combobox-sheet': SheetDefinition<{ payload: Opened }>;
  }
}

export const openCombobox = (payload: Opened): void => void SheetManager.show(sheetId, { payload });

export const closeCombobox = (): Promise<unknown> => SheetManager.hide(sheetId);

export function ComboboxSheet({ payload }: SheetProps<'combobox-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''} scrolls={false}>
      {payload?.list}
    </BottomSheet>
  );
}
