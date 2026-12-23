import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { BottomSheet } from './bottom-sheet';
import { SheetButton, SheetButtons } from './sheet-buttons';

const sheetId = 'confirm-sheet';

type ConfirmRequest = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
  readonly destroys?: boolean;
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'confirm-sheet': SheetDefinition<{ payload: ConfirmRequest; returnValue: boolean | undefined }>;
  }
}

export async function confirm(request: ConfirmRequest): Promise<boolean> {
  const answer = await SheetManager.show(sheetId, { payload: request });
  return answer ?? false;
}

export function ConfirmSheet({ payload }: SheetProps<'confirm-sheet'>) {
  const answer = (value: boolean) => void SheetManager.hide(sheetId, { payload: value });
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''}>
      <Text>{payload?.message}</Text>
      <SheetButtons>
        <SheetButton onPress={() => answer(false)}>Cancel</SheetButton>
        <SheetButton look={payload?.destroys ? 'danger' : 'primary'} onPress={() => answer(true)}>
          {payload?.confirmLabel}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
