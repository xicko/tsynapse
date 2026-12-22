import type { AdbConnection, Device } from '@tsynapse/api';
import { Wifi } from '@tamagui/lucide-icons';
import type { SheetDefinition, SheetProps } from 'react-native-actions-sheet';
import { Button, YStack } from 'tamagui';

import { useAdbConnections } from '@/features/remote/adb-connections';

import { ConfigForm } from './config-form';
import { useDevice } from './devices-queries';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'adb-port-sheet': SheetDefinition<{ payload: { readonly deviceId: string } }>;
  }
}

function parse(input: string) {
  const text = input.trim();
  const adbPort = Number(text);
  if (!/^\d+$/.test(text) || adbPort < 1 || adbPort > 65_535) {
    return { problem: 'Enter a port from 1 to 65535.' };
  }
  return { adbPort };
}

export function portsInUse(
  { addresses, config }: Pick<Device, 'addresses' | 'config'>,
  connections: readonly Pick<AdbConnection, 'serial'>[],
): readonly number[] {
  const ports = connections.flatMap(({ serial }) => {
    const [, address = '', port] = /^\[?(.+?)\]?:(\d+)$/.exec(serial) ?? [];
    return addresses.includes(address) ? [Number(port)] : [];
  });
  return [...new Set(ports)].filter((port) => port !== config.adbPort);
}

function AdbPortForm({ deviceId }: { readonly deviceId: string }) {
  const { data: device } = useDevice(deviceId);
  const { data: connections = [] } = useAdbConnections();
  const ports = device ? portsInUse(device, connections) : [];
  return (
    <ConfigForm
      sheetId="adb-port-sheet"
      deviceId={deviceId}
      title="Set ADB port"
      label="ADB port"
      name="adbPort"
      savedMessage="ADB port saved"
      removal={{ adbPort: 0 }}
      parse={parse}
      input={{
        placeholder: '5555',
        inputMode: 'numeric',
        maxLength: 5,
        hint: 'The port under Wireless debugging on the device, or 5555 after adb tcpip 5555.',
      }}
    >
      {(choose) =>
        ports.length > 0 ? (
          <YStack gap="$2">
            {ports.map((port) => (
              <Button
                key={port}
                justify="flex-start"
                icon={Wifi}
                onPress={() => choose({ adbPort: port })}
              >
                {`Use ${port}, which a computer is connected to`}
              </Button>
            ))}
          </YStack>
        ) : null
      }
    </ConfigForm>
  );
}

export function AdbPortSheet({ payload }: SheetProps<'adb-port-sheet'>) {
  return payload ? <AdbPortForm deviceId={payload.deviceId} /> : null;
}
