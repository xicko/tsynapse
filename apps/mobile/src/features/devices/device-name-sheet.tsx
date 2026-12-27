import { t } from '@lingui/core/macro';
import { Smartphone } from '@tamagui/lucide-icons';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';

import { ConfigForm, type ConfigSheet } from './config-form';
import { tailnetNameOf } from './device-facts';
import { useDevice } from './devices-queries';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'device-name-sheet': SheetDefinition<ConfigSheet>;
  }
}

const longestName = 64;

function parse(input: string) {
  const name = input.trim();
  return name ? { name } : { problem: t`Enter a name.` };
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
      title={t`Rename`}
      label={t`Name`}
      name="name"
      savedMessage={t`Renamed`}
      removal={{ name: '' }}
      automatic={fromTailnet && t`${fromTailnet}, from Tailscale.`}
      parse={parse}
      input={{
        placeholder: fromTailnet,
        maxLength: longestName,
        autoCapitalize: 'sentences',
        hint: t`Only in tsynapse`,
      }}
      suggestions={
        isNew
          ? [
              {
                title: t`Use “${callsItself}”, its own name`,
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
