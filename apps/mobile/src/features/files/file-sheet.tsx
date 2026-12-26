import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { SheetScroll } from '@/components/sheet-scroll';

import { FileDetails } from './file-details';

const sheetId = 'file-sheet';
const shareOfScreen = 0.7;

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'file-sheet': SheetDefinition<{ payload: { readonly fileId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);
const closeAfterwards = () => close;

export function FileSheet({ payload }: SheetProps<'file-sheet'>) {
  return (
    <BottomSheet id={sheetId} title="File">
      <SheetScroll shareOfScreen={shareOfScreen}>
        {payload ? (
          <FileDetails fileId={payload.fileId} onStarted={close} onDelete={closeAfterwards} />
        ) : null}
      </SheetScroll>
    </BottomSheet>
  );
}
