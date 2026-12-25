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
  readonly instead?: { readonly label: string; readonly onPress: () => void };
};

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'confirm-sheet': SheetDefinition<{
      payload: ConfirmRequest;
      returnValue: ConfirmRequest | undefined;
    }>;
  }
}

export async function confirm(request: ConfirmRequest): Promise<boolean> {
  const answer = await SheetManager.show(sheetId, { payload: request });
  return answer === request;
}

export function ConfirmSheet({ payload }: SheetProps<'confirm-sheet'>) {
  const answer = (agreedTo?: ConfirmRequest) =>
    void SheetManager.hide(sheetId, { payload: agreedTo });
  const instead = payload?.instead;
  const chooseInstead = () => {
    answer();
    instead?.onPress();
  };
  return (
    <BottomSheet id={sheetId} title={payload?.title ?? ''}>
      <Text>{payload?.message}</Text>
      <SheetButtons>
        <SheetButton onPress={() => answer()}>Cancel</SheetButton>
        {instead ? <SheetButton onPress={chooseInstead}>{instead.label}</SheetButton> : null}
        <SheetButton
          look={payload?.destroys ? 'danger' : 'primary'}
          onPress={() => answer(payload)}
        >
          {payload?.confirmLabel}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
