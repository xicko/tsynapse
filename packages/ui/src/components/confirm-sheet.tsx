import { t } from '@lingui/core/macro';

import { SheetManager, type SheetProps } from '../sheets';
import { BottomSheet } from './bottom-sheet';
import { sheetId, type ConfirmRequest } from './confirm';
import { IconButton } from './icon-button';
import { SheetButton, SheetButtons } from './sheet-buttons';
import { Text } from './text';

const titleLines = 3;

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
            marginInlineEnd="auto"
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
