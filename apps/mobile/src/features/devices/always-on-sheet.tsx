import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { openSheet } from '@/sheets/open-sheet';

import { alwaysOnOptions } from './always-on';
import { ConfigChoice } from './config-choice';
import { useDevice } from './devices-queries';

const sheetId = 'always-on-sheet';
const title = 'Always on';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'always-on-sheet': SheetDefinition<{ payload: { readonly deviceId: string } }>;
  }
}

export function openAlwaysOn(deviceId: string) {
  void openSheet(sheetId, { deviceId });
}

export function AlwaysOnSheet({ payload }: SheetProps<'always-on-sheet'>) {
  const { data: device } = useDevice(payload?.deviceId ?? '');
  return (
    <BottomSheet id={sheetId} title={title} subtitle={device?.displayName}>
      {payload ? (
        <ConfigChoice
          deviceId={payload.deviceId}
          setting="alwaysOn"
          label={title}
          options={alwaysOnOptions}
          note="A computer that you turned off with tsynapse is never missed. This message takes the place of the ones about online and offline."
          close={() => SheetManager.hide(sheetId)}
        />
      ) : null}
    </BottomSheet>
  );
}
