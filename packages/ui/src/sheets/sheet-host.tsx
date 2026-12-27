import { Fragment, useEffect, type ComponentType, type ReactNode } from 'react';

import { letSheetsOpen, SheetAround, useShownSheets, type SheetComponents } from './shown-sheets';

type SheetHostProps = {
  readonly sheets: SheetComponents;
  readonly around?: ComponentType<{ readonly children: ReactNode }>;
};

export function SheetHost({ sheets, around: Around = Fragment }: SheetHostProps) {
  const shown = useShownSheets();
  useEffect(() => letSheetsOpen(sheets), [sheets]);
  return shown.map((sheet) => {
    const Sheet = sheets[sheet.id];
    if (!Sheet) return null;
    return (
      <SheetAround key={sheet.key} value={sheet}>
        <Around>
          <Sheet sheetId={sheet.id} payload={sheet.payload} />
        </Around>
      </SheetAround>
    );
  });
}
