import { ConfirmSheet } from '@tsynapse/ui';
import { SheetRegister } from 'react-native-actions-sheet';

import { AdbPortSheet } from '@/features/devices/adb-port-sheet';
import { DeviceControlSheet } from '@/features/devices/device-control-sheet';
import { MacAddressSheet } from '@/features/devices/mac-address-sheet';
import { FileSheet } from '@/features/files/file-sheet';
import { UploadSheet } from '@/features/files/upload-sheet';
import { RemoteDeviceSheet } from '@/features/remote/remote-device-sheet';
import { HubAddressSheet } from '@/features/settings/hub-address-sheet';

const sheets = {
  'adb-port-sheet': AdbPortSheet,
  'confirm-sheet': ConfirmSheet,
  'device-control-sheet': DeviceControlSheet,
  'file-sheet': FileSheet,
  'hub-address-sheet': HubAddressSheet,
  'job-sheet': JobSheet,
  'mac-address-sheet': MacAddressSheet,
  'notification-filter-sheet': NotificationFilterSheet,
  'notification-rule-sheet': NotificationRuleSheet,
  'notification-rules-sheet': NotificationRulesSheet,
  'notification-sheet': NotificationSheet,
  'remote-device-sheet': RemoteDeviceSheet,
  'upload-sheet': UploadSheet,
};

export function AppSheets() {
  return <SheetRegister sheets={sheets} />;
}
