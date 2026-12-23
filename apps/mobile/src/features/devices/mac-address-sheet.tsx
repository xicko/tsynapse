import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { ConfigForm, type ConfigSheet } from './config-form';
import { useDevice } from './devices-queries';
import { macAddressOf, originOfMacAddress, parseMacAddress } from './mac-address';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'mac-address-sheet': SheetDefinition<ConfigSheet>;
  }
}

function parse(input: string) {
  const macAddress = parseMacAddress(input);
  if (macAddress === undefined) return { problem: 'Enter 12 hex digits, like 00:00:5e:00:53:01.' };
  return { macAddress };
}

function MacAddressForm({ deviceId }: { readonly deviceId: string }) {
  const { data: device } = useDevice(deviceId);
  const found = device && { ...device, config: { ...device.config, macAddress: undefined } };
  const address = found && macAddressOf(found);
  return (
    <ConfigForm
      sheetId="mac-address-sheet"
      deviceId={deviceId}
      title="Set MAC address"
      label="MAC address"
      name="macAddress"
      savedMessage="MAC address saved"
      removal={{ macAddress: '' }}
      automatic={address && `${address}. ${originOfMacAddress(found)}.`}
      parse={parse}
      input={{
        placeholder: address ?? '00:00:5e:00:53:01',
        hint: 'The address of its network card. A node on the same network sends the wake packet.',
      }}
    />
  );
}

export function MacAddressSheet({ payload }: SheetProps<'mac-address-sheet'>) {
  return payload ? <MacAddressForm deviceId={payload.deviceId} /> : null;
}
