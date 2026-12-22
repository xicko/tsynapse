import { ConfirmSheet } from '@tsynapse/ui';
import { SheetRegister } from 'react-native-actions-sheet';

import { HubAddressSheet } from '@/features/settings/hub-address-sheet';

const sheets = {
  'confirm-sheet': ConfirmSheet,
  'hub-address-sheet': HubAddressSheet,
};

export function AppSheets() {
  return <SheetRegister sheets={sheets} />;
}
