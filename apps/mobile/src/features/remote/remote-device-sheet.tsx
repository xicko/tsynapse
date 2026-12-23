import type { Device } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, Button, useSheetScrollLimit } from '@tsynapse/ui';
import { ScrollView, SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { H6, Text, XStack, YGroup, YStack } from 'tamagui';

import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';

import { useRemoteStore } from './remote-store';

const sheetId = 'remote-device-sheet';

declare module 'react-native-actions-sheet' {
  interface Sheets {
    'remote-device-sheet': SheetDefinition;
  }
}

type DeviceOptionProps = {
  readonly device: Device;
  readonly chosen: boolean;
};

async function askForPort(deviceId: string): Promise<boolean> {
  const saved = await SheetManager.show('adb-port-sheet', { payload: { deviceId } });
  return Boolean(saved?.adbPort);
}

async function choose(deviceId: string, ready: boolean) {
  if (!ready && !(await askForPort(deviceId))) return;
  useRemoteStore.getState().selectDevice(deviceId);
  await SheetManager.hide(sheetId);
}

function onlineFirst(devices: readonly Device[]): readonly Device[] {
  return [...devices.filter(({ online }) => online), ...devices.filter(({ online }) => !online)];
}

function DeviceOption({ device, chosen }: DeviceOptionProps) {
  const address = adbAddress(device);
  const selected = chosen && address !== undefined;
  const hint = address ?? 'Set an ADB port first';
  const status = device.online ? hint : `${hint} (offline)`;
  return (
    <Button
      height="auto"
      minH={44}
      py="$3"
      look={selected ? 'selected' : 'secondary'}
      role="radio"
      aria-checked={selected}
      aria-label={`${device.displayName}, ${status}`}
      onPress={() => void choose(device.id, address !== undefined)}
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

export function RemoteDeviceSheet() {
  const chosenId = useRemoteStore((state) => state.deviceId);
  const maxHeight = useSheetScrollLimit();
  const devices = onlineFirst(useDevices().data?.filter(isAndroid) ?? []);
  return (
    <BottomSheet id={sheetId} title="Select device">
      <ScrollView style={{ maxHeight }}>
        <YGroup role="radiogroup" aria-label="Android devices" gap="$0.5">
          {devices.map((device) => (
            <DeviceOption key={device.id} device={device} chosen={device.id === chosenId} />
          ))}
        </YGroup>
      </ScrollView>
    </BottomSheet>
  );
}
