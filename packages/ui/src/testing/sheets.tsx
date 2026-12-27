import type { ReactNode } from 'react';

import { ConfirmSheet } from '../components/confirm-sheet';
import { PickerSheet } from '../dates/picker-sheet';
import { ComboboxSheet } from '../fields/combobox-sheet';
import { MenuSheet } from '../menu/menu-sheet';
import { SheetProvider, SheetRegister } from '../sheets';

const sheets = {
  'combobox-sheet': ComboboxSheet,
  'confirm-sheet': ConfirmSheet,
  'menu-sheet': MenuSheet,
  'picker-sheet': PickerSheet,
};

export function WithSheets({ children }: { readonly children?: ReactNode }) {
  return (
    <SheetProvider>
      <SheetRegister sheets={sheets} />
      {children}
    </SheetProvider>
  );
}
