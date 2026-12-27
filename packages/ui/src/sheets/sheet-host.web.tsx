import { useEffect } from 'react';

import {
  letSheetsOpen,
  SheetAround,
  useShownSheets,
  type SheetComponents,
} from './shown-sheets.web';

export function SheetHost({ sheets }: { readonly sheets: SheetComponents }) {
  const shown = useShownSheets();
  useEffect(() => letSheetsOpen(sheets), [sheets]);
  return shown.map((sheet) => {
    const Sheet = sheets[sheet.id];
    if (!Sheet) return null;
    return (
      <SheetAround key={sheet.key} value={sheet}>
        <Sheet sheetId={sheet.id} payload={sheet.payload} />
      </SheetAround>
    );
  });
}
