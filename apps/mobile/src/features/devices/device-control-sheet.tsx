import type { Device } from '@tsynapse/api';
import { IdCard, Info, ScreenShare, Terminal } from '@tamagui/lucide-icons';
import { BottomSheet } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useWindowDimensions } from 'react-native';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';
import { Button, YGroup, YStack } from 'tamagui';

import { openShell } from '@/features/remote/open-shell';
import { QueryView } from '@/queries/query-view';

import { ConfigSwitches } from './config-switches';
import { CopyButton } from './copy-button';
import { adbAddress, isAndroid, isComputer, mainAddress } from './device-facts';
import { useDevice } from './devices-queries';
import { openRemoteDesktop, remoteDesktopOf } from './remote-desktop';
import { WakeButton } from './wake-button';

const sheetId = 'device-control-sheet';

type SheetPayload = { readonly deviceId: string; readonly fromDetails?: boolean };

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'device-control-sheet': SheetDefinition<{ payload: SheetPayload }>;
  }
}

const hide = () => SheetManager.hide(sheetId);

function AndroidControls({ device }: { readonly device: Device }) {
  const address = adbAddress(device);
  return (
    <>
      <Button
        justify="flex-start"
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('adb-port-sheet', { payload: { deviceId: device.id } })
        }
      >
        {address ? `ADB port: ${device.config.adbPort}` : 'Set ADB port'}
      </Button>
      {address ? (
        <Button
          justify="flex-start"
          icon={Terminal}
          onPress={() => void hide().then(() => openShell(device.id))}
        >
          Open Shell
        </Button>
      ) : null}
    </>
  );
}

function ComputerControls({ device }: { readonly device: Device }) {
  const { macAddress } = device.config;
  const remoteDesktop = remoteDesktopOf(device);
  return (
    <>
      {macAddress && !device.current ? (
        <WakeButton device={device} onWoken={() => void hide()} />
      ) : null}
      {remoteDesktop ? (
        <Button
          justify="flex-start"
          icon={ScreenShare}
          onPress={() => void hide().then(() => openRemoteDesktop(remoteDesktop))}
        >
          Open Remote Desktop
        </Button>
      ) : null}
      <Button
        justify="flex-start"
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('mac-address-sheet', { payload: { deviceId: device.id } })
        }
      >
        {macAddress ? `MAC address: ${macAddress}` : 'Set MAC address for Wake on LAN'}
      </Button>
    </>
  );
}

type ControlsProps = {
  readonly device: Device;
  readonly fromDetails: boolean;
};

function Controls({ device, fromDetails }: ControlsProps) {
  const address = mainAddress(device);
  return (
    <YStack gap="$3">
      <YGroup gap="$0.5">
        {fromDetails ? null : (
          <Button
            justify="flex-start"
            icon={Info}
            onPress={() =>
              void hide().then(() =>
                router.push({
                  pathname: '/devices/[deviceId]',
                  params: { deviceId: device.id },
                }),
              )
            }
          >
            Details
          </Button>
        )}
        {address ? <CopyButton align="flex-start" label="Copy IP" text={address} /> : null}
        {isAndroid(device) ? <AndroidControls device={device} /> : null}
        {isComputer(device) ? <ComputerControls device={device} /> : null}
      </YGroup>
      <ConfigSwitches device={device} />
    </YStack>
  );
}

function DeviceControls({ deviceId, fromDetails = false }: SheetPayload) {
  const { height } = useWindowDimensions();
  const query = useDevice(deviceId);
  const device = query.data;
  return (
    <BottomSheet
      id={sheetId}
      title={device?.displayName ?? 'Device'}
      subtitle={device && [device.os, mainAddress(device)].filter(Boolean).join(' - ')}
    >
      <ScrollView style={{ maxHeight: height * 0.7 }}>
        <QueryView query={query} loading="Loading the device…" failed="Could not load the device">
          {(loaded) => <Controls device={loaded} fromDetails={fromDetails} />}
        </QueryView>
      </ScrollView>
    </BottomSheet>
  );
}

export function DeviceControlSheet({ payload }: SheetProps<'device-control-sheet'>) {
  return payload ? <DeviceControls {...payload} /> : null;
}
