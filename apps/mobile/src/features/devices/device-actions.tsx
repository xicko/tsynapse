import type { Device } from '@tsynapse/api';
import { Power, ScreenShare, SlidersHorizontal, Terminal } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import type { ComponentProps } from 'react';
import { SheetManager } from 'react-native-actions-sheet';

import { openShell } from '@/features/remote/open-shell';

import { adbAddress, isAndroid, isComputer } from './device-facts';
import { macAddressOf } from './mac-address';
import { openRemoteDesktop, remoteDesktopOf } from './remote-desktop';
import { useWake } from './use-wake';

type DeviceProps = { readonly device: Device };

type IconButtonProps = Pick<ComponentProps<typeof Button>, 'icon' | 'busy' | 'onPress'> & {
  readonly label: string;
};

function IconButton({ label, ...rest }: IconButtonProps) {
  return <Button look="ghost" width={44} height={44} p={0} aria-label={label} {...rest} />;
}

export function showControls({ id }: Pick<Device, 'id'>): void {
  void SheetManager.show('device-control-sheet', { payload: { deviceId: id } });
}

function WakeAction({ device }: DeviceProps) {
  const { wake, waking } = useWake(device);
  const label = `${waking ? 'Waking' : 'Wake'} ${device.displayName}`;
  return <IconButton label={label} icon={Power} busy={waking} onPress={wake} />;
}

export function UsualAction({ device }: DeviceProps) {
  const { id, displayName, online, current } = device;
  if (isComputer(device) && !online && !current && macAddressOf(device)) {
    return <WakeAction device={device} />;
  }
  if (isAndroid(device) && online && adbAddress(device)) {
    return (
      <IconButton
        label={`Open the shell of ${displayName}`}
        icon={Terminal}
        onPress={() => openShell(id)}
      />
    );
  }
  const remoteDesktop = online ? remoteDesktopOf(device) : undefined;
  if (remoteDesktop) {
    return (
      <IconButton
        label={`Open the screen of ${displayName}`}
        icon={ScreenShare}
        onPress={() => void openRemoteDesktop(remoteDesktop)}
      />
    );
  }
  return (
    <IconButton
      label={`Control ${displayName}`}
      icon={SlidersHorizontal}
      onPress={() => showControls(device)}
    />
  );
}
