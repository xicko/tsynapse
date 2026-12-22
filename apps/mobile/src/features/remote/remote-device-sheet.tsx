import type { Device } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet } from '@tsynapse/ui';
import { useWindowDimensions } from 'react-native';
import {
  ScrollView,
  SheetManager,
  type SheetDefinition,
  type SheetProps,
} from 'react-native-actions-sheet';
import { Button, H6, Text, XStack, YGroup, YStack } from 'tamagui';

import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';

import { useRemoteStore } from './remote-store';

const sheetId = 'remote-device-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'remote-device-sheet': SheetDefinition<{
      payload: { readonly selectedId: string | undefined };
    }>;
  }
}

type DeviceOptionProps = {
  readonly device: Device;
  readonly selected: boolean;
};

function choose(deviceId: string, ready: boolean) {
  useRemoteStore.getState().selectDevice(deviceId);
  if (ready) void SheetManager.hide(sheetId);
  else void SheetManager.show('adb-port-sheet', { payload: { deviceId } });
}

function DeviceOption({ device, selected }: DeviceOptionProps) {
  const address = adbAddress(device);
  const hint = address ?? 'Set an ADB port first';
  const status = device.online ? hint : `${hint} (offline)`;
  return (
    <Button
      height="auto"
      minH={44}
      py="$3"
      themeInverse={selected}
      role="radio"
      aria-checked={selected}
      aria-label={`${device.displayName}, ${status}`}
      onPress={() => choose(device.id, address !== undefined)}
    >
      <XStack flex={1} items="center" justify="space-between" gap="$2">
        <YStack flex={1} items="flex-start">
          <H6 numberOfLines={1}>{device.displayName}</H6>
          <Text fontSize="$2">{status}</Text>
        </YStack>
        {selected ? <Check size={20} /> : null}
      </XStack>
    </Button>
  );
}

export function RemoteDeviceSheet({ payload }: SheetProps<'remote-device-sheet'>) {
  const { height } = useWindowDimensions();
  const devices = useDevices().data?.filter(isAndroid) ?? [];
  return (
    <BottomSheet id={sheetId} title="Select device">
      <ScrollView style={{ maxHeight: height * 0.6 }}>
        <YGroup role="radiogroup" aria-label="Android devices" gap="$0.5">
          {devices.map((device) => (
            <DeviceOption
              key={device.id}
              device={device}
              selected={device.id === payload?.selectedId}
            />
          ))}
        </YGroup>
      </ScrollView>
    </BottomSheet>
  );
}
