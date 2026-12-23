import type { Device } from '@tsynapse/api';
import { IdCard, Info, ScreenShare, Terminal } from '@tamagui/lucide-icons';
import { BottomSheet, Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useWindowDimensions } from 'react-native';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';
import { YStack } from 'tamagui';

import { openShell } from '@/features/remote/open-shell';
import { QueryView } from '@/queries/query-view';

import { ConfigSwitches } from './config-switches';
import { CopyButton } from './copy-button';
import { adbAddress, adbPortOf, isAndroid, isComputer, mainAddress } from './device-facts';
import { useDevice } from './devices-queries';
import { macAddressOf } from './mac-address';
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
      <Row
        title={address ? `ADB port: ${device.config.adbPort}` : 'Set ADB port'}
        icon={IdCard}
        onPress={() =>
          void SheetManager.show('adb-port-sheet', { payload: { deviceId: device.id } })
        }
      >
        {address ? `ADB port: ${adbPortOf(device)}` : 'Set ADB port'}
      </Button>
      {address ? (
        <Row
          title="Open Shell"
          icon={Terminal}
          onPress={() => void hide().then(() => openShell(device.id))}
        />
      ) : null}
    </>
  );
}

function ComputerControls({ device }: { readonly device: Device }) {
  const macAddress = macAddressOf(device);
  const remoteDesktop = remoteDesktopOf(device);
  return (
    <>
      {macAddress && !device.current ? (
        <WakeButton device={device} onWoken={() => void hide()} />
      ) : null}
      {remoteDesktop ? (
        <Row
          title="Open Remote Desktop"
          icon={ScreenShare}
          onPress={() => void hide().then(() => openRemoteDesktop(remoteDesktop))}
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

type ControlsProps = {
  readonly device: Device;
  readonly fromDetails: boolean;
};

function Controls({ device, fromDetails }: ControlsProps) {
  const address = mainAddress(device);
  return (
    <YStack gap="$3">
      <Group>
        {fromDetails ? null : (
          <Row
            title="Details"
            icon={Info}
            onPress={() =>
              void hide().then(() =>
                router.push({
                  pathname: '/devices/[deviceId]',
                  params: { deviceId: device.id },
                }),
              )
            }
          />
        )}
        {address ? <CopyRow label="Copy IP" text={address} /> : null}
        {isAndroid(device) ? <AndroidControls device={device} /> : null}
        {isComputer(device) ? <ComputerControls device={device} /> : null}
      </Group>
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
