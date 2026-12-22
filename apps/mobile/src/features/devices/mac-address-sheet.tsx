import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { ConfigForm } from './config-form';
import { parseMacAddress } from './mac-address';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'mac-address-sheet': SheetDefinition<{ payload: { readonly deviceId: string } }>;
  }
}

function parse(input: string) {
  const macAddress = parseMacAddress(input);
  if (macAddress === undefined) return { problem: 'Enter 12 hex digits, like 00:00:5e:00:53:01.' };
  return { macAddress };
}

export function MacAddressSheet({ payload }: SheetProps<'mac-address-sheet'>) {
  if (!payload) return null;
  return (
    <ConfigForm
      sheetId="mac-address-sheet"
      deviceId={payload.deviceId}
      title="Set MAC address"
      label="MAC address"
      name="macAddress"
      savedMessage="MAC address saved"
      removal={{ macAddress: '' }}
      parse={parse}
      input={{
        placeholder: '00:00:5e:00:53:01',
        hint: 'The address of its network card. A node on the same network sends the wake packet.',
      }}
    />
  );
}
