import { t } from '@lingui/core/macro';
import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from '@tsynapse/ui/sheets';

import { FileDetails } from './file-details';

const sheetId = 'file-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'file-sheet': SheetDefinition<{ payload: { readonly fileId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);
const closeAfterwards = () => close;

export function FileSheet({ payload }: SheetProps<'file-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`File`}>
      {payload ? (
        <FileDetails fileId={payload.fileId} onStarted={close} onDelete={closeAfterwards} />
      ) : null}
    </BottomSheet>
  );
}
