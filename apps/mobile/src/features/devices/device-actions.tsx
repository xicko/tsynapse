import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { Ellipsis, Power, ScreenShare, Smartphone } from '@tamagui/lucide-icons';
import { IconButton, showMenu, type MenuItem } from '@tsynapse/ui';

import { openShell } from '@/features/remote/open-shell';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { isAndroid, isComputer, takesControl } from './device-facts';
import { useDevices } from './devices-queries';
import { macAddressOf } from './mac-address';
import { isRestarting } from './power/power-view';
import { openRemoteDesktop, remoteDesktopOf, useWaysToScreens } from './remote-desktop';
import { useWake } from './use-wake';
import { whoWakes, whyNobodyWakes } from './wake-help';
import { wakeResultOf } from './wake-result';

type DeviceProps = { readonly device: Device };

export function mayWake(device: Device): boolean {
  const { hostsHub, online, current } = device;
  const isKnown = isComputer(device) && !hostsHub && macAddressOf(device) !== undefined;
  if (!isKnown || online || current) return false;
  return !whyNobodyWakes(device) || wakeResultOf(device)?.open === true || isRestarting(device);
}

function wakeLabel(name: string, now: { restarting: boolean; waking: boolean }): string {
  if (now.restarting) return t`Restarting ${name}`;
  return now.waking ? t`Waking ${name}` : t`Wake ${name}`;
}

export function WakeAction({ device }: DeviceProps) {
  const { wake, waking } = useWake(device);
  const restarting = isRestarting(device);
  const devices = useItemsOf(useDevices(), t`devices`);
  const now = useNow();
  const action = wakeLabel(device.displayName, { restarting, waking });
  const helper = restarting || waking ? undefined : whoWakes(device, devices, now);
  const label = [action, helper].filter(Boolean).join('. ');
  return <IconButton label={label} icon={Power} busy={waking || restarting} onPress={wake} />;
}

type UsualActionProps = DeviceProps & { readonly menu: readonly MenuItem[] };

export function UsualAction({ device, menu }: UsualActionProps) {
  const { id, displayName, online, belongsToOther } = device;
  const ways = useWaysToScreens();
  if (mayWake(device)) return <WakeAction device={device} />;
  if (isAndroid(device) && online && takesControl(device)) {
    return (
      <IconButton
        label={t`Phone control of ${displayName}`}
        icon={Smartphone}
        onPress={() => openShell(id)}
      />
    );
  }
  const mayOpen = online && !belongsToOther;
  const remoteDesktop = mayOpen ? remoteDesktopOf(device, ways) : undefined;
  if (remoteDesktop) {
    return (
      <IconButton
        label={t`Open the screen of ${displayName}`}
        icon={ScreenShare}
        onPress={() => void openRemoteDesktop(remoteDesktop)}
      />
    );
  }
  return (
    <IconButton
      label={t`More for ${displayName}`}
      icon={Ellipsis}
      onPress={(pressed) => showMenu(displayName, menu, pressed)}
    />
  );
}
