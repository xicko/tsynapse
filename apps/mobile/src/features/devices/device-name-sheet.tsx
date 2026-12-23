import { Smartphone } from '@tamagui/lucide-icons';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';

import { ConfigForm, type ConfigSheet } from './config-form';
import { tailnetNameOf } from './device-facts';
import { useDevice } from './devices-queries';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'device-name-sheet': SheetDefinition<ConfigSheet>;
  }
}

const longestName = 64;

function parse(input: string) {
  const name = input.trim();
  return name ? { name } : { problem: 'Enter a name.' };
}

function DeviceNameForm({ deviceId }: { readonly deviceId: string }) {
  const { data: device } = useDevice(deviceId);
  const fromTailnet = device && tailnetNameOf(device);
  const callsItself = device?.facts?.chosenName?.slice(0, longestName);
  const isNew = callsItself && callsItself !== device?.displayName;
  return (
    <ConfigForm
      sheetId="device-name-sheet"
      deviceId={deviceId}
      title="Rename"
      label="Name"
      name="name"
      savedMessage="Renamed"
      removal={{ name: '' }}
      automatic={fromTailnet && `${fromTailnet}, from Tailscale.`}
      parse={parse}
      input={{
        placeholder: fromTailnet,
        maxLength: longestName,
        autoCapitalize: 'sentences',
        hint: 'Only tsynapse uses this name. The name on your tailnet stays the same.',
      }}
      suggestions={
        isNew
          ? [
              {
                title: `Use “${callsItself}”, its own name`,
                icon: Smartphone,
                values: { name: callsItself },
              },
            ]
          : []
      }
    />
  );
}

export function DeviceNameSheet({ payload }: SheetProps<'device-name-sheet'>) {
  return payload ? <DeviceNameForm deviceId={payload.deviceId} /> : null;
}
