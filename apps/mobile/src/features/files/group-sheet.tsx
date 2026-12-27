import { t } from '@lingui/core/macro';
import { BottomSheet } from '@tsynapse/ui';
import {
  SheetList,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from '@tsynapse/ui/sheets';

import { GroupDetails } from './group-details';

const sheetId = 'group-sheet';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'group-sheet': SheetDefinition<{ payload: { readonly groupId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);
const closeAfterwards = () => close;

export function GroupSheet({ payload }: SheetProps<'group-sheet'>) {
  return (
    <BottomSheet id={sheetId} title={t`Files sent together`} scrolls={false}>
      {payload ? (
        <GroupDetails
          groupId={payload.groupId}
          onStarted={close}
          onDelete={closeAfterwards}
          draw={(list) => <SheetList {...list} />}
        />
      ) : null}
    </BottomSheet>
  );
}
