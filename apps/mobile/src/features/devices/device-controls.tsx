import type { Device } from '@tsynapse/api';
import { IdCard, Info, Pencil, ScreenShare, Smartphone } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { SheetManager } from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { openShell } from '@/features/remote/open-shell';

import { ConfigSwitches } from './config-switches';
import { CopyRow } from './copy-button';
import { adbAddress, adbPortOf, isAndroid, isComputer, mainAddress } from './device-facts';
import { macAddressOf } from './mac-address';
import { openRemoteDesktop, remoteDesktopOf } from './remote-desktop';
import { WakeButton } from './wake-button';

type ControlsProps = {
  readonly device: Device;
  readonly leave?: () => Promise<unknown>;
};

const stay = () => Promise.resolve();

function AndroidControls({ device, leave = stay }: ControlsProps) {
  const address = adbAddress(device);
  return (
    <>
      <Row
        title={address ? `ADB port: ${adbPortOf(device)}` : 'Set ADB port'}
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('adb-port-sheet', { payload: { deviceId: device.id } })
        }
      />
      {address ? (
        <Row
          title="Phone control"
          icon={Smartphone}
          onPress={() => void leave().then(() => openShell(device.id))}
        />
      ) : null}
    </>
  );
}

function ComputerControls({ device, leave = stay }: ControlsProps) {
  const macAddress = macAddressOf(device);
  const remoteDesktop = remoteDesktopOf(device);
  return (
    <>
      {macAddress && !device.current ? <WakeButton device={device} /> : null}
      {remoteDesktop ? (
        <Row
          title="Open Remote Desktop"
          icon={ScreenShare}
          onPress={() => void leave().then(() => openRemoteDesktop(remoteDesktop))}
        />
      ) : null}
      <Row
        title={macAddress ? `MAC address: ${macAddress}` : 'Set MAC address for Wake on LAN'}
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('mac-address-sheet', { payload: { deviceId: device.id } })
        }
      />
    </>
  );
}

export function DeviceControls({ device, leave }: ControlsProps) {
  const address = mainAddress(device);
  return (
    <YStack gap="$3">
      <Group>
        {leave ? (
          <Row
            title="Details"
            icon={Info}
            onPress={() =>
              void leave().then(() =>
                router.push({
                  pathname: '/devices/[deviceId]',
                  params: { deviceId: device.id },
                }),
              )
            }
          />
        ) : null}
        {address ? <CopyRow label="Copy IP" text={address} /> : null}
        <Row
          title="Rename"
          icon={Pencil}
          onPress={() =>
            void SheetManager.show('device-name-sheet', { payload: { deviceId: device.id } })
          }
        />
        {isAndroid(device) ? <AndroidControls device={device} leave={leave} /> : null}
        {isComputer(device) ? <ComputerControls device={device} leave={leave} /> : null}
      </Group>
      <ConfigSwitches device={device} />
    </YStack>
  );
}
