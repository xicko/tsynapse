import { t } from '@lingui/core/macro';
import type { X } from '@tamagui/lucide-icons';

import { SheetManager, type SheetProps } from '../sheets';
import type { PictureName } from '../theme/pictures';
import { BottomSheet } from './bottom-sheet';
import { IconButton } from './icon-button';
import { SheetButton, SheetButtons } from './sheet-buttons';
import { Text } from './text';

const sheetId = 'confirm-sheet';
const titleLines = 3;

export type ConfirmRequest = {
  readonly title: string;
  readonly message: string;
  readonly confirmLabel: string;
  readonly icon: PictureName;
  readonly because: 'lost' | 'access' | 'outside';
  readonly instead?: {
    readonly label: string;
    readonly icon: typeof X;
    readonly onPress: () => void;
  };
};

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
            self="center"
            label={instead.label}
            icon={instead.icon}
            onPress={chooseInstead}
          />
        ) : null}
        <SheetButton icon="dismiss" onPress={() => answer()}>{t`Cancel`}</SheetButton>
        <SheetButton
          icon={payload?.icon ?? 'agree'}
          look={payload?.because === 'lost' ? 'danger' : 'primary'}
          onPress={() => answer(payload)}
        >
          {payload?.confirmLabel}
        </SheetButton>
      </SheetButtons>
    </BottomSheet>
  );
}
