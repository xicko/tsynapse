import { t } from '@lingui/core/macro';
import type { AdbConnection, Device } from '@tsynapse/api';
import { Wifi } from '@tamagui/lucide-icons';
import type { SheetDefinition, SheetProps } from '@tsynapse/ui/sheets';

import { useAdbConnections } from '@/features/remote/adb-connections';
import { useItemsOf } from '@/queries/items-of';

import { ConfigForm, type ConfigSheet } from './config-form';
import { adbPortOf, originOfFoundPort } from './device-facts';
import { useDevice } from './devices-queries';

declare module '@tsynapse/ui/sheets' {
  interface Sheets {
    'adb-port-sheet': SheetDefinition<ConfigSheet>;
  }
}

function parse(input: string) {
  const text = input.trim();
  const adbPort = Number(text);
  if (!/^\d+$/.test(text) || adbPort < 1 || adbPort > 65_535) {
    return { problem: t`Enter a port from 1 to 65535.` };
  }
  return { adbPort };
}

function portsInUse(
  device: Pick<Device, 'addresses' | 'config' | 'foundAdbPort'>,
  connections: readonly Pick<AdbConnection, 'serial'>[],
): readonly number[] {
  const ports = connections.flatMap(({ serial }) => {
    const [, address = '', port] = /^\[?(.+?)\]?:(\d+)$/.exec(serial) ?? [];
    return device.addresses.includes(address) ? [Number(port)] : [];
  });
  return [...new Set(ports)].filter((port) => port !== adbPortOf(device));
}

function AdbPortForm({ deviceId }: { readonly deviceId: string }) {
  const { data: device } = useDevice(deviceId);
  const connections = useItemsOf(useAdbConnections(), t`computers`);
  const ports = device ? portsInUse(device, connections) : [];
  const found = device?.foundAdbPort;
  return (
    <ConfigForm
      sheetId="adb-port-sheet"
      deviceId={deviceId}
      title={t`Set ADB port`}
      label={t`ADB port`}
      name="adbPort"
      savedMessage={t`ADB port saved`}
      removal={{ adbPort: 0 }}
      automatic={found && `${found.port}. ${originOfFoundPort(found)}.`}
      parse={parse}
      input={{
        placeholder: String(found?.port ?? 5555),
        inputMode: 'numeric',
        maxLength: 5,
        hint: t`The port under Wireless debugging on the device, or 5555 after adb tcpip 5555.`,
      }}
      suggestions={ports.map((port) => ({
        icon: Wifi,
        title: t`Use ${port}, which a computer is connected to`,
        values: { adbPort: port },
      }))}
    />
  );
}

export function AdbPortSheet({ payload }: SheetProps<'adb-port-sheet'>) {
  return payload ? <AdbPortForm deviceId={payload.deviceId} /> : null;
}
