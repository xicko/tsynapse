import { BottomSheet } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition, type SheetProps } from 'react-native-actions-sheet';

import { SheetScroll } from '@/components/sheet-scroll';
import { QueryView } from '@/queries/query-view';

import { DeviceControls } from './device-controls';
import { mainAddress, systemOf } from './device-facts';
import { useDevice } from './devices-queries';

const sheetId = 'device-control-sheet';
const shareOfScreen = 0.7;

type SheetPayload = { readonly deviceId: string; readonly opensScreen?: boolean };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'device-control-sheet': SheetDefinition<{ payload: SheetPayload }>;
  }
}

const hide = () => SheetManager.hide(sheetId);

function DeviceSheet({ deviceId, opensScreen = false }: SheetPayload) {
  const query = useDevice(deviceId);
  const device = query.data;
  return (
    <BottomSheet
      id={sheetId}
      title={device?.displayName ?? 'Device'}
      subtitle={
        device &&
        [device.facts?.model, systemOf(device), mainAddress(device)].filter(Boolean).join(' · ')
      }
    >
      <SheetScroll shareOfScreen={shareOfScreen}>
        <QueryView
          query={query}
          loading="Loading the device…"
          failed="Could not load the device"
          fits="content"
        >
          {(loaded) => <DeviceControls device={loaded} leave={hide} opensScreen={opensScreen} />}
        </QueryView>
      </SheetScroll>
    </BottomSheet>
  );
}

export function DeviceControlSheet({ payload }: SheetProps<'device-control-sheet'>) {
  return payload ? <DeviceSheet {...payload} /> : null;
}
