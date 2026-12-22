import { ConfirmSheet } from '@tsynapse/ui';
import { SheetRegister } from 'react-native-actions-sheet';

import { AdbPortSheet } from '@/features/devices/adb-port-sheet';
import { DeviceControlSheet } from '@/features/devices/device-control-sheet';
import { MacAddressSheet } from '@/features/devices/mac-address-sheet';
import { RemoteDeviceSheet } from '@/features/remote/remote-device-sheet';
import { HubAddressSheet } from '@/features/settings/hub-address-sheet';

const sheets = {
  'adb-port-sheet': AdbPortSheet,
  'confirm-sheet': ConfirmSheet,
  'device-control-sheet': DeviceControlSheet,
  'hub-address-sheet': HubAddressSheet,
  'mac-address-sheet': MacAddressSheet,
  'remote-device-sheet': RemoteDeviceSheet,
};

export function AppSheets() {
  return <SheetRegister sheets={sheets} />;
}
