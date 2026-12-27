import type { ElementType } from 'react';
import { SheetProvider, SheetRegister } from 'react-native-actions-sheet';

type SheetHostProps = { readonly sheets: Readonly<Record<string, ElementType>> };

export function SheetHost({ sheets }: SheetHostProps) {
  return (
    <SheetProvider>
      <SheetRegister sheets={sheets} />
    </SheetProvider>
  );
}
