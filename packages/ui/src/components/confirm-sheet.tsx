import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text, XStack } from 'tamagui';
import { Button } from './button';

import { BottomSheet } from './bottom-sheet';

const sheetId = 'confirm-sheet';

type ConfirmRequest = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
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
      <XStack gap="$3">
        <Button flex={1} onPress={() => answer(false)}>
          Cancel
        </Button>
        <Button flex={1} look="primary" onPress={() => answer(true)}>
          {payload?.confirmLabel}
        </Button>
      </XStack>
    </BottomSheet>
  );
}
