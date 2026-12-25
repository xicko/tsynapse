import type { Device } from '@tsynapse/api';
import { Power, ScreenShare, SlidersHorizontal, Smartphone } from '@tamagui/lucide-icons';
import { Button } from '@tsynapse/ui';
import type { ComponentProps } from 'react';

import { openShell } from '@/features/remote/open-shell';
import { useHubAddress } from '@/hub/use-hub-address';
import { useNow } from '@/time/use-now';

import { adbAddress, isAndroid, isComputer } from './device-facts';
import { useDevices } from './devices-queries';
import { macAddressOf } from './mac-address';
import { isRestarting } from './power/power-view';
import { openRemoteDesktop, remoteDesktopOf } from './remote-desktop';
import { showControls } from './show-controls';
import { useWake } from './use-wake';
import { whoWakes, whyNobodyWakes } from './wake-help';
import { wakeResultOf } from './wake-result';

type DeviceProps = { readonly device: Device };

type IconButtonProps = Pick<ComponentProps<typeof Button>, 'icon' | 'busy' | 'onPress'> & {
  readonly label: string;
};

function IconButton({ label, ...rest }: IconButtonProps) {
  return <Button look="ghost" width={44} height={44} p={0} aria-label={label} {...rest} />;
}

function WakeAction({ device }: DeviceProps) {
  const { wake, waking } = useWake(device);
  const restarting = isRestarting(device);
  const { data: devices = [] } = useDevices();
  const now = useNow();
  const action = `${restarting ? 'Restarting' : waking ? 'Waking' : 'Wake'} ${device.displayName}`;
  const helper = restarting || waking ? undefined : whoWakes(device, devices, now);
  const label = [action, helper].filter(Boolean).join('. ');
  return <IconButton label={label} icon={Power} busy={waking || restarting} onPress={wake} />;
}

export function UsualAction({ device }: DeviceProps) {
  const { id, displayName, online, current, belongsToOther } = device;
  const hubAddress = useHubAddress();
  const mayWake = isComputer(device) && !device.hostsHub && macAddressOf(device) !== undefined;
  const sleeps = mayWake && !online && !current;
  if (sleeps && (!whyNobodyWakes(device) || wakeResultOf(device)?.open || isRestarting(device))) {
    return <WakeAction device={device} />;
  }
  if (isAndroid(device) && online && adbAddress(device)) {
    return (
      <IconButton
        label={`Phone control of ${displayName}`}
        icon={Smartphone}
        onPress={() => openShell(id)}
      />
    );
  }
  const mayOpen = online && !belongsToOther;
  const remoteDesktop = mayOpen ? remoteDesktopOf(device, hubAddress) : undefined;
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
