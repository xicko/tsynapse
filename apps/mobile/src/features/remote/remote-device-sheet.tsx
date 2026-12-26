import type { Device } from '@tsynapse/api';
import { Check } from '@tamagui/lucide-icons';
import { BottomSheet, Button } from '@tsynapse/ui';
import { SheetManager, type SheetDefinition } from 'react-native-actions-sheet';
import { H6, Text, XStack, YGroup, YStack } from 'tamagui';

import { SheetScroll } from '@/components/sheet-scroll';
import { adbAddress, isAndroid } from '@/features/devices/device-facts';
import { useDevices } from '@/features/devices/devices-queries';

import { usePhonesOnCable } from './adb-connections';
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
  readonly onCable: boolean;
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

function DeviceOption({ device, chosen, onCable }: DeviceOptionProps) {
  const address = adbAddress(device);
  const ready = onCable || address !== undefined;
  const selected = chosen && ready;
  const hint = address ?? 'Set an ADB port first';
  const overTailscale = device.online ? hint : `${hint} (offline)`;
  const status = onCable ? 'By cable' : overTailscale;
  return (
    <Button
      height="auto"
      minH={44}
      py="$3"
      look={selected ? 'selected' : 'secondary'}
      role="radio"
      aria-checked={selected}
      aria-label={`${device.displayName}, ${status}`}
      onPress={() => void choose(device.id, ready)}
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
  const plugged = usePhonesOnCable();
  const devices = onlineFirst(useDevices().data?.filter(isAndroid) ?? []);
  return (
    <BottomSheet id={sheetId} title="Select device">
      <SheetScroll>
        <YGroup role="radiogroup" aria-label="Android devices" gap="$0.5">
          {devices.map((device) => (
            <DeviceOption
              key={device.id}
              device={device}
              chosen={device.id === chosenId}
              onCable={plugged?.has(device.id) ?? false}
            />
          ))}
        </YGroup>
      </SheetScroll>
    </BottomSheet>
  );
}
