import { BottomSheet, useSheetScrollLimit } from '@tsynapse/ui';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';

import { FileDetails } from './file-details';

const sheetId = 'file-sheet';
const shareOfScreen = 0.7;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'file-sheet': SheetDefinition<{ payload: { readonly fileId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);
const closeAfterwards = () => close;

export function FileSheet({ payload }: SheetProps<'file-sheet'>) {
  const maxHeight = useSheetScrollLimit(shareOfScreen);
  return (
    <BottomSheet id={sheetId} title="File">
      <ScrollView style={{ maxHeight }}>
        {payload ? (
          <FileDetails fileId={payload.fileId} onStarted={close} onDelete={closeAfterwards} />
        ) : null}
      </ScrollView>
    </BottomSheet>
  );
}
