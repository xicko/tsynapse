import type { X } from '@tamagui/lucide-icons';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';
import { Text } from 'tamagui';

import { BottomSheet } from './bottom-sheet';
import { IconButton } from './icon-button';
import { SheetButton, SheetButtons } from './sheet-buttons';

const sheetId = 'confirm-sheet';
const titleLines = 3;

type ConfirmRequest = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
  readonly destroys?: boolean;
  readonly instead?: {
    readonly label: string;
    readonly icon: typeof X;
    readonly onPress: () => void;
  };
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
    <BottomSheet id={sheetId} title={payload?.title ?? ''} titleLines={titleLines}>
      <Text>{payload?.message}</Text>
      <SheetButtons>
        {instead ? (
          <IconButton
            look="secondary"
            mr="auto"
            label={instead.label}
            icon={instead.icon}
            onPress={chooseInstead}
          />
        ) : null}
        <SheetButton onPress={() => answer()}>Cancel</SheetButton>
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
