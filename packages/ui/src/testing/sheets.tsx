import type { ReactNode } from 'react';

import { ConfirmSheet } from '../components/confirm-sheet';
import { MenuSheet } from '../menu/menu-sheet';
import { SheetProvider, SheetRegister } from '../sheets';

const sheets = { 'confirm-sheet': ConfirmSheet, 'menu-sheet': MenuSheet };

export function WithSheets({ children }: { readonly children?: ReactNode }) {
  return (
    <SheetProvider>
      <SheetRegister sheets={sheets} />
      {children}
    </SheetProvider>
  );
}
