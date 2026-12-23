import { BottomSheet } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import {
  FlatList,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';

import { GroupDetails } from './group-details';

const sheetId = 'group-sheet';
const shareOfScreen = 0.7;

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'group-sheet': SheetDefinition<{ payload: { readonly groupId: string } }>;
  }
}

const close = () => void SheetManager.hide(sheetId);
const closeAfterwards = () => close;

export function GroupSheet({ payload }: SheetProps<'group-sheet'>) {
  const maxHeight = useWindowDimensions().height * shareOfScreen;
  return (
    <BottomSheet id={sheetId} title="Files sent together">
      {payload ? (
        <GroupDetails
          groupId={payload.groupId}
          onStarted={close}
          onDelete={closeAfterwards}
          draw={(list) => <FlatList {...list} style={{ maxHeight }} />}
        />
      ) : null}
    </BottomSheet>
  );
}
